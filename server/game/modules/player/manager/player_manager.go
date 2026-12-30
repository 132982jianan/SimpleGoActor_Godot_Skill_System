package manager

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	commonactor "simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/crypto"
	"simplegoactor/server/common/db/mmo"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/mapscene"
	mapengine "simplegoactor/server/game/modules/mapscene/engine"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/session"
)

/*
MMO 玩家领域管理器，在 PlayerActor 邮箱内串行管理主档加载、脏存盘、英雄切换、加点、天赋、地图传送（含本服<->跨服直连切服）与战斗成长同步
*/
type PlayerManager struct {
	appConfig            *config.AppConfig                  `inject:""` //读取当前同构节点槽位 ID 与运行模式（normal/cross）
	runtimeConfigService *configcenter.RuntimeConfigService `inject:""` //读取 deploy.yml 登录/切服票据密钥
	clientMsgDispatcher  *network.ClientMsgDispatcher       `inject:""` //按 MsgId 分发已认证玩家的全部业务上行协议
	sessionService       *session.SessionService            `inject:""` //向玩家当前在线 SessionActor 投递下行响应与推送
	mapService           *mapscene.MapService               `inject:""` //调用本节点 MapActor 处理进离图、移动与 GAS 战斗
}

/*
功能: HandlePlayerOnline 加载玩家 MMO 主档、绑定在线会话并注册周期存盘定时任务
*/
func (pm *PlayerManager) HandlePlayerOnline(
	pa *playeractor.PlayerActor,
	onlineAsk *rpcpb.PlayerOnlineAsk,
) (*rpcpb.PlayerOnlineAnswer, error) {
	// 1. 从 MongoDB 始终刷新最新主档（确保跨服传送切回本服时读到最新落盘进度与长效 Status）
	if mongo.Db.DbPlayer == nil {
		return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_UNKNOWN)}, nil
	}
	playerDoc, err := mongo.Db.DbPlayer.FindOne(pa.ID.PlayerID)
	if err != nil || playerDoc == nil {
		return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_LOGIN_NEED_CREATE_ROLE)}, nil
	}
	if playerDoc.HeroID <= 0 {
		playerDoc.HeroID = 1
	}
	if playerDoc.Level <= 0 {
		playerDoc.Level = 1
	}
	if playerDoc.CurrentMapID <= 0 {
		playerDoc.CurrentMapID = config.Global().BirthMapId
	}

	firstSpawn := pa.State.Player == nil
	if firstSpawn {
		pa.State.Player = &model.PlayerModel{Doc: playerDoc}
		saveIntervalSec := int(config.Global().PlayerSaveIntervalSec)
		if saveIntervalSec <= 0 {
			saveIntervalSec = 180
		}
		pm.startPlayerFlushTicker(pa, time.Duration(saveIntervalSec)*time.Second)
		pa.OnClose(func() {
			pm.leaveActiveMapIfAny(pa, "shutdown")
			pm.SavePlayerNow(pa)
		})
	} else {
		pa.State.Player.Doc = playerDoc
	}

	// 2. 更新最新会话 ID 与 IP
	playerModel := pa.State.Player
	playerModel.SessionID = onlineAsk.GetSessionId()
	if onlineAsk.GetClientIp() != "" && playerModel.Doc.ClientIP != onlineAsk.GetClientIp() {
		playerModel.Doc.ClientIP = onlineAsk.GetClientIp()
		playerModel.Dirty = true
	}

	briefBytes, err := proto.Marshal(playerModel.BuildPlayerBrief())
	if err != nil {
		return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_UNKNOWN)}, nil
	}
	return &rpcpb.PlayerOnlineAnswer{
		Ok:       true,
		Code:     int32(clientpb.ErrorCode_OK),
		BriefRaw: briefBytes,
	}, nil
}

/*
功能: HandlePlayerOffline 处理会话断开：先离开当前 MapActor 导出长效 Status 与坐标，再立即落盘
*/
func (pm *PlayerManager) HandlePlayerOffline(
	pa *playeractor.PlayerActor,
	offlineAsk *rpcpb.PlayerOfflineAsk,
) (*rpcpb.PlayerOfflineAnswer, error) {
	if pa.State.Player == nil {
		return &rpcpb.PlayerOfflineAnswer{Ok: true}, nil
	}
	playerModel := pa.State.Player
	if offlineAsk.GetSessionId() > 0 && playerModel.SessionID != offlineAsk.GetSessionId() {
		return &rpcpb.PlayerOfflineAnswer{Ok: true}, nil
	}
	pm.leaveActiveMapIfAny(pa, "offline")
	playerModel.SessionID = 0
	pm.SavePlayerNow(pa)
	return &rpcpb.PlayerOfflineAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerClientRequest 在 PlayerActor 邮箱内串行分发客户端全部业务请求
*/
func (pm *PlayerManager) HandlePlayerClientRequest(
	pa *playeractor.PlayerActor,
	requestAsk *rpcpb.PlayerClientRequestAsk,
) (*rpcpb.PlayerClientRequestAnswer, error) {
	if pa.State.Player == nil || pa.State.Player.Doc == nil {
		return &rpcpb.PlayerClientRequestAnswer{Ok: false}, nil
	}
	messageID := clientpb.MsgId(requestAsk.GetMsgId())
	dispatched := network.Dispatch(pm.clientMsgDispatcher, pa, messageID, requestAsk.GetBody())
	if !dispatched {
		slog.Warn("unhandled player client request", "playerId", pa.ID.PlayerID, "msgId", messageID.String())
	}
	return &rpcpb.PlayerClientRequestAnswer{Ok: dispatched}, nil
}

/*
功能: HandlePlayerPushClientMsg 将远端推送消息转发至当前在线会话
*/
func (pm *PlayerManager) HandlePlayerPushClientMsg(
	pa *playeractor.PlayerActor,
	pushAsk *rpcpb.PlayerPushClientMsgAsk,
) (*rpcpb.PlayerPushClientMsgAnswer, error) {
	if pa.State.Player == nil || pa.State.Player.SessionID <= 0 {
		return &rpcpb.PlayerPushClientMsgAnswer{Pushed: false}, nil
	}
	pm.sessionService.PostSessionActorSendRaw(pa.State.Player.SessionID, pushAsk.GetMsgId(), pushAsk.GetBody())
	return &rpcpb.PlayerPushClientMsgAnswer{Pushed: true}, nil
}

/*
功能: HandleSyncCombatProgress 接收 MapActor 单向异步回报的击杀经验/战绩并触发升级与属性点/天赋点发放
*/
func (pm *PlayerManager) HandleSyncCombatProgress(
	pa *playeractor.PlayerActor,
	ask *rpcpb.PlayerSyncCombatProgressAsk,
) (*rpcpb.PlayerSyncCombatProgressAnswer, error) {
	if pa.State.Player == nil || pa.State.Player.Doc == nil {
		return &rpcpb.PlayerSyncCombatProgressAnswer{Ok: false}, nil
	}
	doc := pa.State.Player.Doc
	doc.PvpKills += ask.GetPvpKillsDelta()
	doc.PvpDeaths += ask.GetPvpDeathsDelta()
	doc.MonsterKills += ask.GetMonsterKillsDelta()
	if ask.GetPosX() > 0 && ask.GetPosY() > 0 {
		doc.PosX = ask.GetPosX()
		doc.PosY = ask.GetPosY()
	}

	leveledUp := false
	if ask.GetExpGain() > 0 {
		doc.Exp += ask.GetExpGain()
		maxLv := config.Global().MaxLevel
		if maxLv <= 0 {
			maxLv = 30
		}
		for doc.Level < maxLv {
			lvCfg := config.Tables().TbHeroLevelConfig.Get(doc.Level)
			if lvCfg == nil || lvCfg.ExpRequired <= 0 || doc.Exp < lvCfg.ExpRequired {
				break
			}
			doc.Exp -= lvCfg.ExpRequired
			doc.Level++
			doc.FreeAttrPoints += lvCfg.AttrPointsGain
			doc.FreeTalentPoints += lvCfg.TalentPointsGain
			leveledUp = true
		}
	}
	pa.State.Player.Dirty = true

	// 推送最新主档摘要；若升级则同步刷新 MapActor 内的 ScalableValue 等级缩放属性
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})
	if leveledUp && pa.State.Player.ActiveMapKey != "" {
		pm.syncGrowthToActiveMap(pa, false)
	}
	return &rpcpb.PlayerSyncCombatProgressAnswer{Ok: true}, nil
}

/*
功能: HandleForceReturnCity 私人演武房被关闭时异步切回圣光主城并通知客户端
*/
func (pm *PlayerManager) HandleForceReturnCity(
	pa *playeractor.PlayerActor,
	ask *rpcpb.PlayerForceReturnCityAsk,
) (*rpcpb.PlayerForceReturnCityAnswer, error) {
	if pa.State.Player == nil || pa.State.Player.Doc == nil {
		return &rpcpb.PlayerForceReturnCityAnswer{Ok: false}, nil
	}
	if pa.State.Player.ActiveMapKey == ask.GetFromMapKey() {
		pa.State.Player.ActiveMapKey = ""
	}
	cityID := config.Global().BirthMapId
	pa.State.Player.Doc.CurrentMapID = cityID
	pa.State.Player.Doc.CurrentMapKey = pm.mapService.PublicMapKey(cityID)
	pa.State.Player.Doc.PosX = float32(config.Global().BirthPosX)
	pa.State.Player.Doc.PosY = float32(config.Global().BirthPosY)
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SWITCH_PUSH, &clientpb.MapSwitchPush{
		MapId:  cityID,
		MapKey: pa.State.Player.Doc.CurrentMapKey,
		Reason: ask.GetReason(),
	})
	return &rpcpb.PlayerForceReturnCityAnswer{Ok: true}, nil
}

// ==================== 英雄切换、属性加点与天赋修饰器 ====================

func (pm *PlayerManager) HandleGetHeroProfile(pa *playeractor.PlayerActor) {
	pm.SendProtoToPlayer(pa, clientpb.MsgId_GET_HERO_PROFILE_RESP, &clientpb.GetHeroProfileResp{
		Code:            clientpb.ErrorCode_OK,
		Brief:           pa.State.Player.BuildPlayerBrief(),
		AllocatedAttrs:  pa.State.Player.BuildAllocatedAttrs(),
		LearnedTalents:  pa.State.Player.LearnedTalentsForHero(pa.State.Player.Doc.HeroID),
		ActiveAbilities: pm.resolveActiveAbilities(pa),
	})
}

func (pm *PlayerManager) HandleSwitchHero(pa *playeractor.PlayerActor, req *clientpb.SwitchHeroReq) {
	heroCfg := config.Tables().TbHeroConfig.Get(req.GetHeroId())
	if heroCfg == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_SWITCH_HERO_RESP, &clientpb.SwitchHeroResp{Code: clientpb.ErrorCode_HERO_NOT_FOUND})
		return
	}
	doc := pa.State.Player.Doc
	doc.HeroID = heroCfg.Id
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	activeAbilities := pm.syncGrowthToActiveMap(pa, true)
	pm.SendProtoToPlayer(pa, clientpb.MsgId_SWITCH_HERO_RESP, &clientpb.SwitchHeroResp{
		Code:            clientpb.ErrorCode_OK,
		Brief:           pa.State.Player.BuildPlayerBrief(),
		LearnedTalents:  pa.State.Player.LearnedTalentsForHero(doc.HeroID),
		ActiveAbilities: activeAbilities,
	})
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})
}

func (pm *PlayerManager) HandleAllocateAttr(pa *playeractor.PlayerActor, req *clientpb.AllocateAttrReq) {
	pts := req.GetPoints()
	doc := pa.State.Player.Doc
	if pts <= 0 {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_ALLOCATE_ATTR_RESP, &clientpb.AllocateAttrResp{Code: clientpb.ErrorCode_INVALID_PARAM})
		return
	}
	if doc.FreeAttrPoints < pts {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_ALLOCATE_ATTR_RESP, &clientpb.AllocateAttrResp{Code: clientpb.ErrorCode_HERO_ATTR_POINTS_NOT_ENOUGH})
		return
	}
	switch req.GetAttrId() {
	case "strength":
		doc.AllocatedAttrs.Strength += pts
	case "intelligence":
		doc.AllocatedAttrs.Intelligence += pts
	case "agility":
		doc.AllocatedAttrs.Agility += pts
	case "vitality":
		doc.AllocatedAttrs.Vitality += pts
	default:
		pm.SendProtoToPlayer(pa, clientpb.MsgId_ALLOCATE_ATTR_RESP, &clientpb.AllocateAttrResp{Code: clientpb.ErrorCode_INVALID_PARAM})
		return
	}
	doc.FreeAttrPoints -= pts
	pa.State.Player.Dirty = true
	pm.syncGrowthToActiveMap(pa, false)
	pm.SendProtoToPlayer(pa, clientpb.MsgId_ALLOCATE_ATTR_RESP, &clientpb.AllocateAttrResp{
		Code:           clientpb.ErrorCode_OK,
		FreeAttrPoints: doc.FreeAttrPoints,
		AllocatedAttrs: pa.State.Player.BuildAllocatedAttrs(),
	})
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})
}

func (pm *PlayerManager) HandleLearnTalent(pa *playeractor.PlayerActor, req *clientpb.LearnTalentReq) {
	doc := pa.State.Player.Doc
	talCfg := config.Tables().TbTalentConfig.Get(req.GetTalentId())
	if talCfg == nil || talCfg.HeroId != doc.HeroID {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_LEARN_TALENT_RESP, &clientpb.LearnTalentResp{Code: clientpb.ErrorCode_HERO_TALENT_NOT_FOUND})
		return
	}
	learned := pa.State.Player.LearnedTalentsForHero(doc.HeroID)
	for _, id := range learned {
		if id == talCfg.Id {
			pm.SendProtoToPlayer(pa, clientpb.MsgId_LEARN_TALENT_RESP, &clientpb.LearnTalentResp{Code: clientpb.ErrorCode_HERO_TALENT_ALREADY_LEARNED})
			return
		}
	}
	cost := talCfg.CostPoints
	if cost <= 0 {
		cost = 1
	}
	if doc.FreeTalentPoints < cost {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_LEARN_TALENT_RESP, &clientpb.LearnTalentResp{Code: clientpb.ErrorCode_HERO_TALENT_POINTS_NOT_ENOUGH})
		return
	}
	doc.FreeTalentPoints -= cost
	learned = append(learned, talCfg.Id)
	pa.State.Player.SetLearnedTalentsForHero(doc.HeroID, learned)
	pm.SavePlayerNow(pa)

	activeAbilities := pm.syncGrowthToActiveMap(pa, false)
	pm.SendProtoToPlayer(pa, clientpb.MsgId_LEARN_TALENT_RESP, &clientpb.LearnTalentResp{
		Code:             clientpb.ErrorCode_OK,
		FreeTalentPoints: doc.FreeTalentPoints,
		LearnedTalents:   learned,
		ActiveAbilities:  activeAbilities,
	})
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})
}

func (pm *PlayerManager) HandleResetTalent(pa *playeractor.PlayerActor) {
	doc := pa.State.Player.Doc
	learned := pa.State.Player.LearnedTalentsForHero(doc.HeroID)
	refund := int32(0)
	for _, tid := range learned {
		if cfg := config.Tables().TbTalentConfig.Get(tid); cfg != nil {
			cost := cfg.CostPoints
			if cost <= 0 {
				cost = 1
			}
			refund += cost
		}
	}
	doc.FreeTalentPoints += refund
	pa.State.Player.SetLearnedTalentsForHero(doc.HeroID, nil)
	pm.SavePlayerNow(pa)

	activeAbilities := pm.syncGrowthToActiveMap(pa, false)
	pm.SendProtoToPlayer(pa, clientpb.MsgId_RESET_TALENT_RESP, &clientpb.ResetTalentResp{
		Code:             clientpb.ErrorCode_OK,
		FreeTalentPoints: doc.FreeTalentPoints,
		LearnedTalents:   nil,
		ActiveAbilities:  activeAbilities,
	})
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})
}

// ==================== 地图进入、本服 <-> 跨服无缝传送、私人演武房与 GAS 战斗转发 ====================

/*
功能: HandleMapEnter 进入玩家当前绑定地图（若上次记录在跨服图但当前连接在本服，优先自动纠偏或走目标地图）
*/
func (pm *PlayerManager) HandleMapEnter(pa *playeractor.PlayerActor) {
	doc := pa.State.Player.Doc
	mapID := doc.CurrentMapID
	mapCfg := config.Tables().TbMapConfig.Get(mapID)
	if mapCfg == nil {
		mapID = config.Global().BirthMapId
		mapCfg = config.Tables().TbMapConfig.Get(mapID)
	}
	isCrossNode := strings.EqualFold(pm.appConfig.Node.ServerMode, "cross")

	// 若断线重连到本服但数据库记录的地图是跨服图且存在健康跨服节点，则直接回城避免误建副本
	if mapCfg.IsCross != isCrossNode {
		targetMode := "normal"
		if mapCfg.IsCross {
			targetMode = "cross"
		}
		if len(rpc.ListHealthyGameNodesByMode(targetMode)) > 0 {
			// 自动返回本节点主地图（正常跨服传送会在连接到 cross1 后进入 1002）
			if !isCrossNode {
				mapID = config.Global().BirthMapId
				mapCfg = config.Tables().TbMapConfig.Get(mapID)
				doc.CurrentMapID = mapID
				doc.CurrentMapKey = pm.mapService.PublicMapKey(mapID)
				doc.PosX = float32(mapCfg.SpawnX)
				doc.PosY = float32(mapCfg.SpawnY)
				pa.State.Player.Dirty = true
			}
		}
	}

	mapKey := doc.CurrentMapKey
	isPrivate := mapCfg.MapType == "PRIVATE"
	if !isPrivate || mapKey == "" {
		mapKey = pm.mapService.PublicMapKey(mapID)
		isPrivate = false
	}

	var savedJSON []byte
	if len(doc.SavedStatuses) > 0 {
		savedJSON, _ = json.Marshal(doc.SavedStatuses)
	}

	enterAns, err := pm.mapService.CallPlayerEnter(mapKey, &rpcpb.MapPlayerEnterAsk{
		PlayerId:          doc.PlayerID,
		SessionId:         pa.State.Player.SessionID,
		Nickname:          doc.Nickname,
		HeroId:            doc.HeroID,
		Level:             doc.Level,
		MapId:             mapID,
		IsPrivate:         isPrivate,
		SpawnX:            doc.PosX,
		SpawnY:            doc.PosY,
		AllocStrength:     doc.AllocatedAttrs.Strength,
		AllocIntelligence: doc.AllocatedAttrs.Intelligence,
		AllocAgility:      doc.AllocatedAttrs.Agility,
		AllocVitality:     doc.AllocatedAttrs.Vitality,
		LearnedTalents:    pa.State.Player.LearnedTalentsForHero(doc.HeroID),
		SavedStatusesJson: savedJSON,
	})
	if err != nil || enterAns == nil || !enterAns.GetOk() {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_ENTER_RESP, &clientpb.MapEnterResp{Code: clientpb.ErrorCode_MAP_NOT_FOUND})
		return
	}
	pa.State.Player.ActiveMapKey = mapKey
	doc.CurrentMapID = mapID
	doc.CurrentMapKey = mapKey
	pa.State.Player.Dirty = true
	pm.sessionService.PostSessionActorSendRaw(pa.State.Player.SessionID, int32(clientpb.MsgId_MAP_ENTER_RESP), enterAns.GetEnterRespRaw())
}

/*
功能: HandleMapChangeMap 执行地图传送（支持本服同节点秒传，以及 本服 normal <-> 跨服 cross 同构节点带数据直连切服传送！）
*/
func (pm *PlayerManager) HandleMapChangeMap(pa *playeractor.PlayerActor, req *clientpb.MapChangeMapReq) {
	doc := pa.State.Player.Doc
	targetMapID := req.GetTargetMapId()
	spawnX, spawnY := float32(0), float32(0)

	// 1. 若通过场景传送阵触发，自动解析传送阵的目标地图与目标坐标
	if req.GetPortalId() > 0 {
		if curCfg := config.Tables().TbMapConfig.Get(doc.CurrentMapID); curCfg != nil {
			grid := mapengine.NewMapGrid(curCfg)
			if portal := grid.FindPortal(req.GetPortalId()); portal != nil {
				targetMapID = portal.TargetMapID
				spawnX = portal.TargetX
				spawnY = portal.TargetY
			}
		}
	}

	targetCfg := config.Tables().TbMapConfig.Get(targetMapID)
	if targetCfg == nil || targetCfg.MapType != "PUBLIC" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CHANGE_MAP_RESP, &clientpb.MapChangeMapResp{Code: clientpb.ErrorCode_MAP_NOT_FOUND})
		return
	}
	if spawnX <= 0 || spawnY <= 0 {
		spawnX = float32(targetCfg.SpawnX)
		spawnY = float32(targetCfg.SpawnY)
	}

	// 2. 先安全离开当前 MapActor 并回收持久化长效 Status
	pm.leaveActiveMapIfAny(pa, "teleport")

	targetMapKey := pm.mapService.PublicMapKey(targetMapID)
	doc.CurrentMapID = targetMapID
	doc.CurrentMapKey = targetMapKey
	doc.PosX = spawnX
	doc.PosY = spawnY
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	// 3. 判断是否需要跨节点直连切服（本服 normal <-> 跨服 cross）
	isCurrentCross := strings.EqualFold(pm.appConfig.Node.ServerMode, "cross")
	if targetCfg.IsCross != isCurrentCross {
		targetMode := "normal"
		if targetCfg.IsCross {
			targetMode = "cross"
		}
		candidates := rpc.ListHealthyGameNodesByMode(targetMode)
		if len(candidates) > 0 {
			targetNode := candidates[0]
			deployCfg := pm.runtimeConfigService.Deploy()
			nowMs := clock.NowMillis()
			token, err := crypto.SignLoginToken(deployCfg.LoginTokenSecret, crypto.LoginTokenPayload{
				LoginType: doc.LoginType,
				LoginName: doc.LoginName,
				ExpireAt:  nowMs + 60_000,
			})
			if err == nil {
				slog.Info("player cross-server map transfer",
					"playerId", doc.PlayerID,
					"fromMode", pm.appConfig.Node.ServerMode,
					"toMode", targetMode,
					"targetMapId", targetMapID,
					"targetWsUrl", targetNode.PublicWSURL(),
				)
				pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CHANGE_MAP_RESP, &clientpb.MapChangeMapResp{
					Code:          clientpb.ErrorCode_OK,
					MapId:         targetMapID,
					MapKey:        targetMapKey,
					IsCross:       targetCfg.IsCross,
					NeedTransfer:  true,
					TargetWsUrl:   targetNode.PublicWSURL(),
					TransferToken: token,
				})
				return
			}
		}
	}

	// 4. 同节点传送（如 1001 圣光主城 <-> 1003 暗影荒野地牢，或单节点回退模式）：直接进入新 MapActor
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CHANGE_MAP_RESP, &clientpb.MapChangeMapResp{
		Code:         clientpb.ErrorCode_OK,
		MapId:        targetMapID,
		MapKey:       targetMapKey,
		IsCross:      targetCfg.IsCross,
		NeedTransfer: false,
	})
	pm.HandleMapEnter(pa)
}

/*
功能: HandleMapCreatePrivate 创建 6 位房号私人演武试炼房并自动进入
*/
func (pm *PlayerManager) HandleMapCreatePrivate(pa *playeractor.PlayerActor, req *clientpb.MapCreatePrivateReq) {
	doc := pa.State.Player.Doc
	allocAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.AllocPrivateMap, &rpcpb.CenterAllocPrivateMapAsk{
		CreatorId:  doc.PlayerID,
		GameNodeId: pm.appConfig.Node.ID,
		MapId:      1004,
		Title:      req.GetTitle(),
	})
	if err != nil || allocAns == nil || !allocAns.GetOk() {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CREATE_PRIVATE_RESP, &clientpb.MapCreatePrivateResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}

	pm.leaveActiveMapIfAny(pa, "enter_private")
	mapCfg := config.Tables().TbMapConfig.Get(1004)
	roomCode := allocAns.GetRoomCode()
	doc.CurrentMapID = 1004
	doc.CurrentMapKey = roomCode
	doc.PosX = float32(mapCfg.SpawnX)
	doc.PosY = float32(mapCfg.SpawnY)
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CREATE_PRIVATE_RESP, &clientpb.MapCreatePrivateResp{
		Code:     clientpb.ErrorCode_OK,
		RoomCode: roomCode,
		MapId:    1004,
	})
	pm.HandleMapEnter(pa)
}

/*
功能: HandleMapJoinPrivate 输入 6 位房号加入私人演武试炼房（若在另一同构节点则自动直连切服）
*/
func (pm *PlayerManager) HandleMapJoinPrivate(pa *playeractor.PlayerActor, req *clientpb.MapJoinPrivateReq) {
	code := strings.TrimSpace(req.GetRoomCode())
	if code == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_JOIN_PRIVATE_RESP, &clientpb.MapJoinPrivateResp{Code: clientpb.ErrorCode_MAP_NOT_FOUND})
		return
	}
	queryAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.QueryPrivateMap, &rpcpb.CenterQueryPrivateMapAsk{RoomCode: code})
	if err != nil || queryAns == nil || !queryAns.GetFound() {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_JOIN_PRIVATE_RESP, &clientpb.MapJoinPrivateResp{Code: clientpb.ErrorCode_MAP_NOT_FOUND})
		return
	}

	doc := pa.State.Player.Doc
	pm.leaveActiveMapIfAny(pa, "join_private")
	mapCfg := config.Tables().TbMapConfig.Get(queryAns.GetMapId())
	if mapCfg == nil {
		mapCfg = config.Tables().TbMapConfig.Get(1004)
	}
	doc.CurrentMapID = mapCfg.Id
	doc.CurrentMapKey = code
	doc.PosX = float32(mapCfg.SpawnX)
	doc.PosY = float32(mapCfg.SpawnY)
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	// 若该私人房位于另一个同构节点，签发切服票据无缝直连
	if queryAns.GetGameNodeId() != pm.appConfig.Node.ID {
		if targetNode, ok := rpc.GetHealthyGameNode(queryAns.GetGameNodeId()); ok {
			deployCfg := pm.runtimeConfigService.Deploy()
			if token, err := crypto.SignLoginToken(deployCfg.LoginTokenSecret, crypto.LoginTokenPayload{
				LoginType: doc.LoginType,
				LoginName: doc.LoginName,
				ExpireAt:  clock.NowMillis() + 60_000,
			}); err == nil {
				pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_JOIN_PRIVATE_RESP, &clientpb.MapJoinPrivateResp{
					Code:     clientpb.ErrorCode_OK,
					RoomCode: code,
					MapId:    mapCfg.Id,
				})
				pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SWITCH_PUSH, &clientpb.MapSwitchPush{
					MapId:         mapCfg.Id,
					MapKey:        code,
					Reason:        "正在前往好友私人演武房...",
					NeedTransfer:  true,
					TargetWsUrl:   targetNode.PublicWSURL(),
					TransferToken: token,
				})
				return
			}
		}
	}

	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_JOIN_PRIVATE_RESP, &clientpb.MapJoinPrivateResp{
		Code:     clientpb.ErrorCode_OK,
		RoomCode: code,
		MapId:    mapCfg.Id,
	})
	pm.HandleMapEnter(pa)
}

/*
功能: HandleMapList 返回全部公共地图（含跨服标识）与当前活跃私人演武房列表
*/
func (pm *PlayerManager) HandleMapList(pa *playeractor.PlayerActor) {
	summaries := make([]*clientpb.MapSummary, 0, 8)
	// 汇总所有同构节点（本服 + 跨服）上的活跃地图人数
	localByKey := make(map[string]*rpcpb.GmActiveMapItem)
	for _, item := range pm.mapService.ListActiveMapSummaries() {
		localByKey[item.GetMapKey()] = item
	}
	for _, node := range rpc.ListHealthyNodes("game") {
		if node.NodeID == pm.appConfig.Node.ID {
			continue
		}
		if ans, err := rpc.CallGame(node.RoutingID(), rpcpb.GameRpcServiceClient.GmListActiveMaps, &rpcpb.GameGmListActiveMapsAsk{}); err == nil && ans != nil {
			for _, item := range ans.GetMaps() {
				localByKey[item.GetMapKey()] = item
			}
		}
	}

	for _, cfg := range config.Tables().TbMapConfig.GetDataList() {
		if cfg.MapType != "PUBLIC" {
			continue
		}
		key := pm.mapService.PublicMapKey(cfg.Id)
		s := &clientpb.MapSummary{
			MapId:    cfg.Id,
			MapKey:   key,
			Name:     cfg.Name,
			AllowPvp: cfg.AllowPvp,
			IsCross:  cfg.IsCross,
		}
		if item := localByKey[key]; item != nil {
			s.PlayerCount = item.GetPlayerCount()
			s.AiCount = item.GetAiHeroCount()
			s.MonsterCount = item.GetMonsterCount()
		}
		summaries = append(summaries, s)
	}
	if privAns, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.ListPrivateMaps, &rpcpb.CenterListPrivateMapsAsk{Page: 1, PageSize: 30}); err == nil && privAns != nil {
		for _, p := range privAns.GetItems() {
			s := &clientpb.MapSummary{
				MapId:     p.GetMapId(),
				MapKey:    p.GetRoomCode(),
				Name:      p.GetTitle(),
				IsPrivate: true,
				AllowPvp:  true,
			}
			if item := localByKey[p.GetRoomCode()]; item != nil {
				s.PlayerCount = item.GetPlayerCount()
				s.AiCount = item.GetAiHeroCount()
				s.MonsterCount = item.GetMonsterCount()
			}
			summaries = append(summaries, s)
		}
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_LIST_RESP, &clientpb.MapListResp{
		Code: clientpb.ErrorCode_OK,
		Maps: summaries,
	})
}

func (pm *PlayerManager) HandleMapMove(pa *playeractor.PlayerActor, req *clientpb.MapMoveReq) {
	if pa.State.Player.ActiveMapKey == "" {
		return
	}
	ans, err := pm.mapService.CallPlayerMove(pa.State.Player.ActiveMapKey, &rpcpb.MapPlayerMoveAsk{
		PlayerId: pa.ID.PlayerID,
		X:        req.GetX(),
		Y:        req.GetY(),
		DirX:     req.GetDirX(),
		DirY:     req.GetDirY(),
		Facing:   req.GetFacing(),
	})
	if err != nil || ans == nil {
		return
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_MOVE_RESP, &clientpb.MapMoveResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
		X:    ans.GetX(),
		Y:    ans.GetY(),
	})
}

func (pm *PlayerManager) HandleMapCastAbility(pa *playeractor.PlayerActor, req *clientpb.MapCastAbilityReq) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CAST_ABILITY_RESP, &clientpb.MapCastAbilityResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, err := pm.mapService.CallCastAbility(pa.State.Player.ActiveMapKey, &rpcpb.MapCastAbilityAsk{
		PlayerId:       pa.ID.PlayerID,
		AbilityId:      req.GetAbilityId(),
		TargetEntityId: req.GetTargetEntityId(),
		AimX:           req.GetAimX(),
		AimY:           req.GetAimY(),
		DirX:           req.GetDirX(),
		DirY:           req.GetDirY(),
	})
	if err != nil || ans == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CAST_ABILITY_RESP, &clientpb.MapCastAbilityResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}
	if len(ans.GetCastRespRaw()) > 0 {
		pm.sessionService.PostSessionActorSendRaw(pa.State.Player.SessionID, int32(clientpb.MsgId_MAP_CAST_ABILITY_RESP), ans.GetCastRespRaw())
		return
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CAST_ABILITY_RESP, &clientpb.MapCastAbilityResp{Code: clientpb.ErrorCode(ans.GetErrorCode())})
}

func (pm *PlayerManager) HandleMapCancelAbility(pa *playeractor.PlayerActor) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CANCEL_ABILITY_RESP, &clientpb.MapCancelAbilityResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, _ := pm.mapService.CallCancelAbility(pa.State.Player.ActiveMapKey, &rpcpb.MapCancelAbilityAsk{PlayerId: pa.ID.PlayerID})
	code := clientpb.ErrorCode_OK
	if ans != nil {
		code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CANCEL_ABILITY_RESP, &clientpb.MapCancelAbilityResp{Code: code})
}

func (pm *PlayerManager) HandleMapRespawn(pa *playeractor.PlayerActor, req *clientpb.MapRespawnReq) {
	if req.GetBackToCity() {
		doc := pa.State.Player.Doc
		cityID := config.Global().BirthMapId
		cityCfg := config.Tables().TbMapConfig.Get(cityID)
		pm.leaveActiveMapIfAny(pa, "respawn_city")
		targetKey := pm.mapService.PublicMapKey(cityID)
		doc.CurrentMapID = cityID
		doc.CurrentMapKey = targetKey
		if cityCfg != nil {
			doc.PosX = float32(cityCfg.SpawnX)
			doc.PosY = float32(cityCfg.SpawnY)
		}
		pa.State.Player.Dirty = true
		pm.SavePlayerNow(pa)

		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_RESPAWN_RESP, &clientpb.MapRespawnResp{
			Code:  clientpb.ErrorCode_OK,
			MapId: cityID,
			X:     doc.PosX,
			Y:     doc.PosY,
		})

		isCurrentCross := strings.EqualFold(pm.appConfig.Node.ServerMode, "cross")
		if cityCfg != nil && cityCfg.IsCross != isCurrentCross {
			targetMode := "normal"
			if cityCfg.IsCross {
				targetMode = "cross"
			}
			if candidates := rpc.ListHealthyGameNodesByMode(targetMode); len(candidates) > 0 {
				deployCfg := pm.runtimeConfigService.Deploy()
				if token, err := crypto.SignLoginToken(deployCfg.LoginTokenSecret, crypto.LoginTokenPayload{
					LoginType: doc.LoginType,
					LoginName: doc.LoginName,
					ExpireAt:  clock.NowMillis() + 60_000,
				}); err == nil {
					pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SWITCH_PUSH, &clientpb.MapSwitchPush{
						MapId:         cityID,
						MapKey:        targetKey,
						Reason:        "正在跨服返回圣光主城复活...",
						IsCross:       cityCfg.IsCross,
						NeedTransfer:  true,
						TargetWsUrl:   candidates[0].PublicWSURL(),
						TransferToken: token,
					})
					return
				}
			}
		}
		pm.HandleMapEnter(pa)
		return
	}
	if pa.State.Player.ActiveMapKey == "" {
		pm.HandleMapEnter(pa)
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_RESPAWN_RESP, &clientpb.MapRespawnResp{
			Code:  clientpb.ErrorCode_OK,
			MapId: pa.State.Player.Doc.CurrentMapID,
		})
		return
	}
	ans, err := pm.mapService.CallPlayerRespawn(pa.State.Player.ActiveMapKey, &rpcpb.MapPlayerRespawnAsk{PlayerId: pa.ID.PlayerID})
	if err != nil || ans == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_RESPAWN_RESP, &clientpb.MapRespawnResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}
	if len(ans.GetRespawnRespRaw()) > 0 {
		pm.sessionService.PostSessionActorSendRaw(pa.State.Player.SessionID, int32(clientpb.MsgId_MAP_RESPAWN_RESP), ans.GetRespawnRespRaw())
		return
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_RESPAWN_RESP, &clientpb.MapRespawnResp{Code: clientpb.ErrorCode(ans.GetErrorCode())})
}

func (pm *PlayerManager) HandleMapSpawnUnit(pa *playeractor.PlayerActor, req *clientpb.MapSpawnUnitReq) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SPAWN_UNIT_RESP, &clientpb.MapSpawnUnitResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, err := pm.mapService.CallSpawnUnit(pa.State.Player.ActiveMapKey, &rpcpb.MapSpawnUnitAsk{
		PlayerId: pa.ID.PlayerID,
		Action:   req.GetAction(),
		ConfigId: req.GetConfigId(),
		Camp:     req.GetCamp(),
		X:        req.GetX(),
		Y:        req.GetY(),
	})
	if err != nil || ans == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SPAWN_UNIT_RESP, &clientpb.MapSpawnUnitResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_SPAWN_UNIT_RESP, &clientpb.MapSpawnUnitResp{
		Code:        clientpb.ErrorCode(ans.GetErrorCode()),
		EntityId:    ans.GetEntityId(),
		AffectedCnt: ans.GetAffectedCnt(),
	})
}

func (pm *PlayerManager) HandleMapTogglePvpCamp(pa *playeractor.PlayerActor, req *clientpb.MapTogglePvpCampReq) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_TOGGLE_PVP_CAMP_RESP, &clientpb.MapTogglePvpCampResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, err := pm.mapService.CallTogglePvpCamp(pa.State.Player.ActiveMapKey, &rpcpb.MapTogglePvpCampAsk{
		PlayerId: pa.ID.PlayerID,
		Camp:     req.GetCamp(),
	})
	if err != nil || ans == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_TOGGLE_PVP_CAMP_RESP, &clientpb.MapTogglePvpCampResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_TOGGLE_PVP_CAMP_RESP, &clientpb.MapTogglePvpCampResp{
		Code: clientpb.ErrorCode(ans.GetErrorCode()),
		Camp: ans.GetCamp(),
	})
}

func (pm *PlayerManager) HandleMapGasDebugSub(pa *playeractor.PlayerActor, req *clientpb.MapGasDebugSubReq) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_GAS_DEBUG_SUB_RESP, &clientpb.MapGasDebugSubResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, err := pm.mapService.CallGasDebugSub(pa.State.Player.ActiveMapKey, &rpcpb.MapGasDebugSubAsk{
		PlayerId:       pa.ID.PlayerID,
		TargetEntityId: req.GetTargetEntityId(),
	})
	if err != nil || ans == nil {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_GAS_DEBUG_SUB_RESP, &clientpb.MapGasDebugSubResp{Code: clientpb.ErrorCode_SERVICE_UNAVAILABLE})
		return
	}
	resp := &clientpb.MapGasDebugSubResp{Code: clientpb.ErrorCode(ans.GetErrorCode())}
	if len(ans.GetSnapRaw()) > 0 {
		snap := &clientpb.GasDebugSnapshot{}
		if err := proto.Unmarshal(ans.GetSnapRaw(), snap); err == nil {
			resp.Snap = snap
		}
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_GAS_DEBUG_SUB_RESP, resp)
}

func (pm *PlayerManager) HandleMapChat(pa *playeractor.PlayerActor, req *clientpb.MapChatReq) {
	if pa.State.Player.ActiveMapKey == "" {
		pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CHAT_RESP, &clientpb.MapChatResp{Code: clientpb.ErrorCode_MAP_NOT_IN_MAP})
		return
	}
	ans, err := pm.mapService.CallMapChat(pa.State.Player.ActiveMapKey, &rpcpb.MapChatAsk{
		PlayerId: pa.ID.PlayerID,
		Content:  req.GetContent(),
	})
	code := clientpb.ErrorCode_SERVICE_UNAVAILABLE
	if err == nil && ans != nil {
		code = clientpb.ErrorCode(ans.GetErrorCode())
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_MAP_CHAT_RESP, &clientpb.MapChatResp{Code: code})
}

// ==================== Insight 运维调参、摘要、存盘与停服 ====================

/*
功能: HandleGmModifyGrowth 受理 Insight 后台对在线玩家的等级、属性点、天赋点、英雄与强制传送调整
*/
func (pm *PlayerManager) HandleGmModifyGrowth(
	pa *playeractor.PlayerActor,
	ask *rpcpb.PlayerGmModifyGrowthAsk,
) (*rpcpb.PlayerGmModifyGrowthAnswer, error) {
	if !pm.ensurePlayerLoaded(pa) {
		return &rpcpb.PlayerGmModifyGrowthAnswer{Ok: false, Message: "玩家档案不存在"}, nil
	}
	doc := pa.State.Player.Doc
	maxLv := config.Global().MaxLevel
	if maxLv <= 0 {
		maxLv = 30
	}
	nextLv := doc.Level + ask.GetLevelDelta()
	if nextLv < 1 {
		nextLv = 1
	}
	if nextLv > maxLv {
		nextLv = maxLv
	}
	doc.Level = nextLv
	doc.FreeAttrPoints += ask.GetAttrPointsDelta()
	if doc.FreeAttrPoints < 0 {
		doc.FreeAttrPoints = 0
	}
	doc.FreeTalentPoints += ask.GetTalentPointsDelta()
	if doc.FreeTalentPoints < 0 {
		doc.FreeTalentPoints = 0
	}

	heroChanged := false
	if ask.GetSwitchHeroId() > 0 && config.Tables().TbHeroConfig.Get(ask.GetSwitchHeroId()) != nil {
		if doc.HeroID != ask.GetSwitchHeroId() {
			doc.HeroID = ask.GetSwitchHeroId()
			heroChanged = true
		}
	}
	pa.State.Player.Dirty = true
	pm.SavePlayerNow(pa)

	if pa.State.Player.ActiveMapKey != "" {
		pm.syncGrowthToActiveMap(pa, heroChanged)
	}
	pm.SendProtoToPlayer(pa, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        pa.State.Player.BuildPlayerBrief(),
		ServerTimeMs: clock.NowMillis(),
	})

	if ask.GetTeleportMapId() > 0 {
		pm.HandleMapChangeMap(pa, &clientpb.MapChangeMapReq{TargetMapId: ask.GetTeleportMapId()})
	}

	return &rpcpb.PlayerGmModifyGrowthAnswer{
		Ok:              true,
		Message:         fmt.Sprintf("已更新（Lv.%d，属性点=%d，天赋点=%d，英雄=%d）", doc.Level, doc.FreeAttrPoints, doc.FreeTalentPoints, doc.HeroID),
		NewLevel:        doc.Level,
		NewAttrPoints:   doc.FreeAttrPoints,
		NewTalentPoints: doc.FreeTalentPoints,
		NewHeroId:       doc.HeroID,
		NewMapId:        doc.CurrentMapID,
	}, nil
}

func (pm *PlayerManager) HandlePlayerGetSummary(pa *playeractor.PlayerActor) (*rpcpb.PlayerGetSummaryAnswer, error) {
	if pa.State.Player == nil || pa.State.Player.Doc == nil {
		return &rpcpb.PlayerGetSummaryAnswer{Ok: false}, nil
	}
	doc := pa.State.Player.Doc
	return &rpcpb.PlayerGetSummaryAnswer{
		Ok:               true,
		PlayerId:         doc.PlayerID,
		AccountKey:       doc.AccountKey,
		Nickname:         doc.Nickname,
		HeroId:           doc.HeroID,
		Level:            doc.Level,
		Exp:              doc.Exp,
		FreeAttrPoints:   doc.FreeAttrPoints,
		FreeTalentPoints: doc.FreeTalentPoints,
		CurrentMapId:     doc.CurrentMapID,
		CurrentMapKey:    doc.CurrentMapKey,
		Online:           pa.State.Player.SessionID > 0,
		UpdatedAt:        doc.UpdatedAt,
	}, nil
}

func (pm *PlayerManager) HandlePlayerFlushTick(pa *playeractor.PlayerActor) (*rpcpb.PlayerFlushTickAnswer, error) {
	pm.SavePlayerNow(pa)
	return &rpcpb.PlayerFlushTickAnswer{Ok: true}, nil
}

func (pm *PlayerManager) HandlePlayerShutdown(pa *playeractor.PlayerActor) (*rpcpb.PlayerShutdownAnswer, error) {
	pm.leaveActiveMapIfAny(pa, "shutdown")
	pm.SavePlayerNow(pa)
	pa.Close()
	return &rpcpb.PlayerShutdownAnswer{Ok: true}, nil
}

// ==================== 内部工具方法 ====================

func (pm *PlayerManager) leaveActiveMapIfAny(pa *playeractor.PlayerActor, reason string) {
	if pa == nil || pa.State.Player == nil || pa.State.Player.ActiveMapKey == "" {
		return
	}
	mapKey := pa.State.Player.ActiveMapKey
	pa.State.Player.ActiveMapKey = ""
	leaveAns, err := pm.mapService.CallPlayerLeave(mapKey, &rpcpb.MapPlayerLeaveAsk{
		PlayerId: pa.ID.PlayerID,
		Reason:   reason,
	})
	if err == nil && leaveAns != nil {
		doc := pa.State.Player.Doc
		if leaveAns.GetLastX() > 0 && leaveAns.GetLastY() > 0 {
			doc.PosX = leaveAns.GetLastX()
			doc.PosY = leaveAns.GetLastY()
		}
		if len(leaveAns.GetSavedStatusesJson()) > 0 {
			var saved []mmo.SavedStatus
			if json.Unmarshal(leaveAns.GetSavedStatusesJson(), &saved) == nil {
				doc.SavedStatuses = saved
			}
		} else {
			doc.SavedStatuses = nil
		}
		pa.State.Player.Dirty = true
	}
}

func (pm *PlayerManager) syncGrowthToActiveMap(pa *playeractor.PlayerActor, heroChanged bool) []int32 {
	if pa.State.Player == nil || pa.State.Player.Doc == nil {
		return nil
	}
	doc := pa.State.Player.Doc
	if pa.State.Player.ActiveMapKey != "" {
		ans, err := pm.mapService.CallSyncGrowth(pa.State.Player.ActiveMapKey, &rpcpb.MapPlayerSyncGrowthAsk{
			PlayerId:          doc.PlayerID,
			HeroId:            doc.HeroID,
			Level:             doc.Level,
			AllocStrength:     doc.AllocatedAttrs.Strength,
			AllocIntelligence: doc.AllocatedAttrs.Intelligence,
			AllocAgility:      doc.AllocatedAttrs.Agility,
			AllocVitality:     doc.AllocatedAttrs.Vitality,
			LearnedTalents:    pa.State.Player.LearnedTalentsForHero(doc.HeroID),
			HeroChanged:       heroChanged,
		})
		if err == nil && ans != nil && ans.GetOk() {
			return ans.GetActiveAbilities()
		}
	}
	return pm.resolveActiveAbilities(pa)
}

func (pm *PlayerManager) resolveActiveAbilities(pa *playeractor.PlayerActor) []int32 {
	doc := pa.State.Player.Doc
	heroCfg := config.Tables().TbHeroConfig.Get(doc.HeroID)
	if heroCfg == nil {
		return nil
	}
	abilities := make([]int32, len(heroCfg.AbilityIds))
	copy(abilities, heroCfg.AbilityIds)
	for _, tid := range pa.State.Player.LearnedTalentsForHero(doc.HeroID) {
		tal := config.Tables().TbTalentConfig.Get(tid)
		if tal != nil && tal.ModifierType == "REPLACE_ABILITY" && len(tal.Params) >= 1 {
			var newID int32
			_, _ = fmt.Sscanf(tal.Params[0], "%d", &newID)
			for i, abID := range abilities {
				if abID == tal.TargetId && newID > 0 {
					abilities[i] = newID
				}
			}
		}
	}
	return abilities
}

func (pm *PlayerManager) SendProtoToPlayer(pa *playeractor.PlayerActor, msgID clientpb.MsgId, protoMessage proto.Message) {
	if pa == nil || pa.State.Player == nil || pa.State.Player.SessionID <= 0 {
		return
	}
	pm.sessionService.PostSessionActorSendProto(pa.State.Player.SessionID, msgID, protoMessage)
}

func (pm *PlayerManager) SavePlayerNow(pa *playeractor.PlayerActor) {
	if pa == nil || pa.State.Player == nil || pa.State.Player.Doc == nil || !pa.State.Player.Dirty {
		return
	}
	doc := pa.State.Player.Doc
	doc.UpdatedAt = clock.NowMillis()
	if mongo.Db.DbPlayer != nil {
		if err := mongo.Db.DbPlayer.Replace(doc.PlayerID, doc); err != nil {
			slog.Error("save db_player failed", "playerId", doc.PlayerID, "error", err)
			return
		}
	}
	pa.State.Player.Dirty = false
}

func (pm *PlayerManager) ensurePlayerLoaded(pa *playeractor.PlayerActor) bool {
	if pa.State.Player != nil && pa.State.Player.Doc != nil {
		return true
	}
	if mongo.Db.DbPlayer == nil {
		return false
	}
	doc, err := mongo.Db.DbPlayer.FindOne(pa.ID.PlayerID)
	if err != nil || doc == nil {
		return false
	}
	pa.State.Player = &model.PlayerModel{Doc: doc}
	return true
}

func (pm *PlayerManager) startPlayerFlushTicker(pa *playeractor.PlayerActor, interval time.Duration) {
	actorID := pa.ID
	doneCh := pa.Done()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-doneCh:
				return
			case <-ticker.C:
				_ = commonactor.PostProto(actorID, &rpcpb.PlayerFlushTickAsk{})
			}
		}
	}()
}
