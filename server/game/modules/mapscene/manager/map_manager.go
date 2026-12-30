package manager

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	commonactor "simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db/mmo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/gas/attribute"
	gasengine "simplegoactor/server/game/modules/gas/engine"
	mapactor "simplegoactor/server/game/modules/mapscene/actor"
	mapengine "simplegoactor/server/game/modules/mapscene/engine"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/session"
)

/*
MMO 地图场景管理器，在各个 MapActor 邮箱内无锁串行处理进离图、移动、GAS 施法、AI/野怪召唤与 20Hz 心跳
*/
type MapManager struct {
	appConfig      *config.AppConfig       `inject:""` //读取当前同构节点 ID 与 ServerMode（normal / cross）
	sessionService *session.SessionService `inject:""` //以非阻塞 Post 方式向在线玩家会话推送地图与战斗帧
}

/*
功能: PublicMapKey 生成公共地图的规范 MapActor 路由键
*/
func PublicMapKey(mapID int32) string {
	return fmt.Sprintf("pub:%d:1", mapID)
}

/*
功能: BootPublicMap 启动期预热常驻公共地图的 MapWorldEngine 与 20Hz 心跳
*/
func (m *MapManager) BootPublicMap(ma *mapactor.MapActor, mapID int32) error {
	return m.ensureWorldInitialized(ma, mapID, false, "", 0)
}

/*
功能: ensureWorldInitialized 懒初始化 MapActor 独占的 MapWorldEngine 与 20Hz 定时 Tick 协程
*/
func (m *MapManager) ensureWorldInitialized(
	ma *mapactor.MapActor,
	mapID int32,
	isPrivate bool,
	roomTitle string,
	creatorID int64,
) error {
	if ma.State.Engine != nil {
		return nil
	}
	mapCfg := config.Tables().TbMapConfig.Get(mapID)
	if mapCfg == nil {
		return fmt.Errorf("map config %d not found", mapID)
	}
	nodeName := fmt.Sprintf("game%d", m.appConfig.Node.ID)
	if strings.EqualFold(m.appConfig.Node.ServerMode, "cross") {
		nodeName = fmt.Sprintf("cross%d", m.appConfig.Node.ID)
	}

	ma.State.IsPrivate = isPrivate
	if isPrivate {
		ma.State.RoomCode = ma.ID.MapKey
	}
	ma.State.RoomTitle = roomTitle
	if ma.State.RoomTitle == "" {
		ma.State.RoomTitle = mapCfg.Name
	}
	ma.State.CreatorID = creatorID
	ma.State.CreatedAtMs = clock.NowMillis()

	ma.State.Engine = mapengine.NewMapWorldEngine(
		ma.ID.MapKey,
		nodeName,
		mapCfg,
		isPrivate,
		func(sessionID int64, msgID clientpb.MsgId, msg proto.Message) {
			m.sessionService.PostSessionActorSendProto(sessionID, msgID, msg)
		},
		func(playerID int64, expGain int64, pvpKills, pvpDeaths, monKills int32, curMapID int32, curMapKey string, x, y float32) {
			// 单向异步 Post 回报 PlayerActor（严禁 MapActor 同步反向 Call PlayerActor）
			_ = commonactor.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerSyncCombatProgressAsk{
				ExpGain:           expGain,
				PvpKillsDelta:     pvpKills,
				PvpDeathsDelta:    pvpDeaths,
				MonsterKillsDelta: monKills,
				MapId:             curMapID,
				MapKey:            curMapKey,
				PosX:              x,
				PosY:              y,
			})
		},
	)

	// 若为荣耀竞技场默认预置 2 名 AI 英雄陪练（狂战士 + 元素法师），进图即可直接切磋！
	if mapID == 1002 && !isPrivate {
		ma.State.Engine.SpawnAIHero(1, 3, 2, 1180, 460)
		ma.State.Engine.SpawnAIHero(2, 3, 2, 1220, 740)
	}

	if !ma.State.TickerStarted {
		ma.State.TickerStarted = true
		m.startMapTicker(ma)
	}
	slog.Info("initialized mmo map actor", "mapKey", ma.ID.MapKey, "mapId", mapID, "isCross", mapCfg.IsCross, "node", nodeName)
	return nil
}

/*
功能: startMapTicker 启动 20Hz（50ms）定时向 MapActor 投递 MapTickAsk 的轻量协程（随 Actor.Done() 自动退出）
*/
func (m *MapManager) startMapTicker(ma *mapactor.MapActor) {
	tickMs := int(config.Global().MapTickMs)
	if tickMs < 20 {
		tickMs = 50
	}
	actorID := ma.ID
	doneCh := ma.Done()
	go func() {
		ticker := time.NewTicker(time.Duration(tickMs) * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-doneCh:
				return
			case <-ticker.C:
				_ = commonactor.PostProto(actorID, &rpcpb.MapTickAsk{})
			}
		}
	}()
}

/*
功能: HandleMapPlayerEnter 处理玩家进入地图（恢复长效 Status 并返回全量实体、载具与技能运行态快照）
*/
func (m *MapManager) HandleMapPlayerEnter(ma *mapactor.MapActor, ask *rpcpb.MapPlayerEnterAsk) (*rpcpb.MapPlayerEnterAnswer, error) {
	if err := m.ensureWorldInitialized(ma, ask.GetMapId(), ask.GetIsPrivate(), ask.GetRoomTitle(), ask.GetCreatorId()); err != nil {
		return &rpcpb.MapPlayerEnterAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_FOUND)}, nil
	}
	world := ma.State.Engine
	nowMs := clock.NowMillis()

	u := world.AddOrUpdatePlayer(
		ask.GetPlayerId(),
		ask.GetSessionId(),
		ask.GetNickname(),
		ask.GetHeroId(),
		ask.GetLevel(),
		ask.GetSpawnX(),
		ask.GetSpawnY(),
		ask.GetAllocStrength(),
		ask.GetAllocIntelligence(),
		ask.GetAllocAgility(),
		ask.GetAllocVitality(),
		ask.GetLearnedTalents(),
	)

	// 恢复跨图/跨服携带的长效持久化 Status
	if len(ask.GetSavedStatusesJson()) > 0 {
		var saved []mmo.SavedStatus
		if err := json.Unmarshal(ask.GetSavedStatusesJson(), &saved); err == nil {
			u.Statuses.RestoreSavedStatuses(saved, nowMs)
		}
	}

	allUnits := world.AllUnits()
	pbEntities := make([]*clientpb.MapEntityInfo, 0, len(allUnits))
	for _, ent := range allUnits {
		pbEntities = append(pbEntities, ent.BuildEntityInfo(nowMs))
	}

	enterResp := &clientpb.MapEnterResp{
		Code:         clientpb.ErrorCode_OK,
		MapId:        world.MapCfg.Id,
		MapKey:       world.MapKey,
		MapName:      ma.State.RoomTitle,
		IsPrivate:    world.IsPrivate,
		AllowPvp:     world.AllowPvp,
		MeEntityId:   u.EntityID,
		Entities:     pbEntities,
		Projectiles:  world.Gas.Carriers().AllProjectileProtos(),
		Fields:       world.Gas.Carriers().AllMagicFieldProtos(nowMs),
		Abilities:    u.Abilities.BuildRuntimeInfos(),
		ServerTimeMs: nowMs,
		IsCross:      world.MapCfg.IsCross,
		NodeName:     world.NodeName,
	}
	raw, _ := proto.Marshal(enterResp)
	return &rpcpb.MapPlayerEnterAnswer{
		Ok:           true,
		ErrorCode:    int32(clientpb.ErrorCode_OK),
		EnterRespRaw: raw,
	}, nil
}

/*
功能: HandleMapPlayerLeave 处理玩家离开地图并导出最新坐标与持久化长效 Status（私人房全空自动回收）
*/
func (m *MapManager) HandleMapPlayerLeave(ma *mapactor.MapActor, ask *rpcpb.MapPlayerLeaveAsk) (*rpcpb.MapPlayerLeaveAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapPlayerLeaveAnswer{Ok: true}, nil
	}
	world := ma.State.Engine
	u := world.RemovePlayer(ask.GetPlayerId())
	ans := &rpcpb.MapPlayerLeaveAnswer{Ok: true}
	if u != nil {
		ans.LastX = u.X
		ans.LastY = u.Y
		saved := u.Statuses.ExportSavedStatuses(clock.NowMillis())
		if len(saved) > 0 {
			ans.SavedStatusesJson, _ = json.Marshal(saved)
		}
	}

	// 私人演武房全部真人玩家离开后自动销毁 MapActor 并释放 Center 6 位房号目录
	if ma.State.IsPrivate && world.PlayerCount() == 0 {
		roomCode := ma.State.RoomCode
		gameNodeID := m.appConfig.Node.ID
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.ReleasePrivateMap, &rpcpb.CenterReleasePrivateMapAsk{
			RoomCode:   roomCode,
			GameNodeId: gameNodeID,
		})
		ma.Close()
	}
	return ans, nil
}

/*
功能: HandleMapPlayerMove 处理玩家移动向量输入（受眩晕/定身拦截与防穿墙校验）
*/
func (m *MapManager) HandleMapPlayerMove(ma *mapactor.MapActor, ask *rpcpb.MapPlayerMoveAsk) (*rpcpb.MapPlayerMoveAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapPlayerMoveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u := ma.State.Engine.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapPlayerMoveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	if !u.Alive {
		return &rpcpb.MapPlayerMoveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_GAS_CASTER_DEAD), X: u.X, Y: u.Y}, nil
	}
	if u.Tags.HasTag("state.stunned", true) {
		u.Moving = false
		return &rpcpb.MapPlayerMoveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_GAS_CASTER_STUNNED), X: u.X, Y: u.Y}, nil
	}
	if u.Tags.HasTag("state.rooted", true) {
		u.Moving = false
		return &rpcpb.MapPlayerMoveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_GAS_CASTER_ROOTED), X: u.X, Y: u.Y}, nil
	}

	dx, dy := ask.GetDirX(), ask.GetDirY()
	mag := float32(math.Hypot(float64(dx), float64(dy)))
	if mag > 0.05 {
		u.MoveDirX = dx / mag
		u.MoveDirY = dy / mag
		u.Facing = float32(math.Atan2(float64(u.MoveDirY), float64(u.MoveDirX)))
		u.Moving = true
	} else {
		u.MoveDirX = 0
		u.MoveDirY = 0
		if ask.GetFacing() != 0 {
			u.Facing = ask.GetFacing()
		}
		u.Moving = false
	}
	u.MoveDirty = true
	return &rpcpb.MapPlayerMoveAnswer{
		Ok:        true,
		ErrorCode: int32(clientpb.ErrorCode_OK),
		X:         u.X,
		Y:         u.Y,
	}, nil
}

/*
功能: HandleMapCastAbility 在 MapActor 内触发玩家 GAS 技能释放
*/
func (m *MapManager) HandleMapCastAbility(ma *mapactor.MapActor, ask *rpcpb.MapCastAbilityAsk) (*rpcpb.MapCastAbilityAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapCastAbilityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u := ma.State.Engine.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapCastAbilityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	code, inst := u.Abilities.TryActivate(ask.GetAbilityId(), gasengine.CastContext{
		TargetEntityID: ask.GetTargetEntityId(),
		AimX:           ask.GetAimX(),
		AimY:           ask.GetAimY(),
		DirX:           ask.GetDirX(),
		DirY:           ask.GetDirY(),
	}, clock.NowMillis())

	resp := &clientpb.MapCastAbilityResp{Code: code}
	if inst != nil {
		resp.Runtime = inst.ToProto()
	}
	raw, _ := proto.Marshal(resp)
	return &rpcpb.MapCastAbilityAnswer{
		Ok:          code == clientpb.ErrorCode_OK,
		ErrorCode:   int32(code),
		CastRespRaw: raw,
	}, nil
}

/*
功能: HandleMapCancelAbility 主动中断玩家当前施法行为树
*/
func (m *MapManager) HandleMapCancelAbility(ma *mapactor.MapActor, ask *rpcpb.MapCancelAbilityAsk) (*rpcpb.MapCancelAbilityAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapCancelAbilityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u := ma.State.Engine.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapCancelAbilityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u.Abilities.CancelActive()
	return &rpcpb.MapCancelAbilityAnswer{Ok: true, ErrorCode: int32(clientpb.ErrorCode_OK)}, nil
}

/*
功能: HandleMapPlayerRespawn 处理阵亡玩家在当前地图出生点满血复活
*/
func (m *MapManager) HandleMapPlayerRespawn(ma *mapactor.MapActor, ask *rpcpb.MapPlayerRespawnAsk) (*rpcpb.MapPlayerRespawnAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapPlayerRespawnAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	world := ma.State.Engine
	u := world.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapPlayerRespawnAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	nowMs := clock.NowMillis()
	if !u.Alive && u.RespawnReadyMs > nowMs {
		return &rpcpb.MapPlayerRespawnAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_GAS_RESPAWN_NOT_READY)}, nil
	}
	u.Alive = true
	u.RespawnReadyMs = 0
	u.X = float32(world.MapCfg.SpawnX)
	u.Y = float32(world.MapCfg.SpawnY)
	u.Attrs.SetHP(u.Attrs.Get(attribute.AttrMaxHealth))
	u.Attrs.SetMP(u.Attrs.Get(attribute.AttrMaxMana))
	u.MoveDirty = true
	world.NotifyUnitStatDirty(u)

	resp := &clientpb.MapRespawnResp{
		Code:  clientpb.ErrorCode_OK,
		MapId: world.MapCfg.Id,
		X:     u.X,
		Y:     u.Y,
		Hp:    int32(math.Round(u.Attrs.HP())),
		Mp:    int32(math.Round(u.Attrs.MP())),
	}
	raw, _ := proto.Marshal(resp)
	return &rpcpb.MapPlayerRespawnAnswer{
		Ok:             true,
		ErrorCode:      int32(clientpb.ErrorCode_OK),
		RespawnRespRaw: raw,
	}, nil
}

/*
功能: HandleMapPlayerSyncGrowth 实时同步玩家英雄切换、升级 ScalableValue、属性加点或天赋修饰器
*/
func (m *MapManager) HandleMapPlayerSyncGrowth(ma *mapactor.MapActor, ask *rpcpb.MapPlayerSyncGrowthAsk) (*rpcpb.MapPlayerSyncGrowthAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapPlayerSyncGrowthAnswer{Ok: false}, nil
	}
	world := ma.State.Engine
	u := world.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapPlayerSyncGrowthAnswer{Ok: false}, nil
	}
	tables := config.Tables()
	heroCfg := tables.TbHeroConfig.Get(ask.GetHeroId())
	if heroCfg == nil {
		return &rpcpb.MapPlayerSyncGrowthAnswer{Ok: false}, nil
	}
	scalePct := int32(1000)
	if lvCfg := tables.TbHeroLevelConfig.Get(ask.GetLevel()); lvCfg != nil {
		scalePct = lvCfg.StatScalePct
	}
	nowMs := clock.NowMillis()

	// 若切换了英雄，彻底清理旧英雄技能、状态与天赋，重新装配新英雄 6 技能与满血满蓝
	if ask.GetHeroChanged() || u.HeroID != ask.GetHeroId() {
		u.Talents.ClearAll()
		u.Abilities.ClearAll()
		u.Statuses.ClearAll(nowMs)
		u.Tags.ClearAll()
		u.HeroID = ask.GetHeroId()
		u.AllocStrength = ask.GetAllocStrength()
		u.AllocIntelligence = ask.GetAllocIntelligence()
		u.AllocAgility = ask.GetAllocAgility()
		u.AllocVitality = ask.GetAllocVitality()
		u.Attrs.ApplyHeroBase(heroCfg, ask.GetLevel(), scalePct, u.AllocStrength, u.AllocIntelligence, u.AllocAgility, u.AllocVitality)
		for _, abID := range heroCfg.AbilityIds {
			if abCfg := tables.TbAbilityConfig.Get(abID); abCfg != nil {
				u.Abilities.LearnAbility(abCfg)
			}
		}
		u.Talents.ApplyTalents(ask.GetLearnedTalents())
		u.Attrs.SetHP(u.Attrs.Get(attribute.AttrMaxHealth))
		u.Attrs.SetMP(u.Attrs.Get(attribute.AttrMaxMana))
	} else {
		u.AllocStrength = ask.GetAllocStrength()
		u.AllocIntelligence = ask.GetAllocIntelligence()
		u.AllocAgility = ask.GetAllocAgility()
		u.AllocVitality = ask.GetAllocVitality()
		u.Attrs.ApplyHeroBase(heroCfg, ask.GetLevel(), scalePct, u.AllocStrength, u.AllocIntelligence, u.AllocAgility, u.AllocVitality)
		u.Talents.ApplyTalents(ask.GetLearnedTalents())
	}

	world.NotifyUnitStatDirty(u)
	world.NotifyUnitAbilityDirty(u)
	world.Broadcast(&clientpb.MapEntityChangePush{
		AddOrUpdate: []*clientpb.MapEntityInfo{u.BuildEntityInfo(nowMs)},
	}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)

	return &rpcpb.MapPlayerSyncGrowthAnswer{
		Ok:              true,
		ActiveAbilities: u.Abilities.ActiveAbilityIDs(),
	}, nil
}

/*
功能: HandleMapSpawnUnit 处理玩家在竞技场/荒野/私人房一键召唤或清理 AI 英雄陪练与野怪
*/
func (m *MapManager) HandleMapSpawnUnit(ma *mapactor.MapActor, ask *rpcpb.MapSpawnUnitAsk) (*rpcpb.MapSpawnUnitAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapSpawnUnitAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	world := ma.State.Engine
	if !world.MapCfg.AllowAiHero && !world.IsPrivate {
		return &rpcpb.MapSpawnUnitAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_SPAWN_NOT_ALLOWED)}, nil
	}
	playerUnit := world.GetPlayerUnit(ask.GetPlayerId())
	sx, sy := ask.GetX(), ask.GetY()
	if (sx <= 0 || sy <= 0) && playerUnit != nil {
		sx = playerUnit.X + 160
		sy = playerUnit.Y
		if world.Grid.IsBlocked(sx, sy, 28) {
			sx = playerUnit.X - 160
		}
	}

	switch ask.GetAction() {
	case "spawn_ai_hero":
		lv := int32(3)
		if playerUnit != nil {
			lv = playerUnit.Attrs.Level()
		}
		camp := ask.GetCamp()
		if camp == 0 && playerUnit != nil && playerUnit.Camp == 1 {
			camp = 2
		} else if camp == 0 && playerUnit != nil && playerUnit.Camp == 2 {
			camp = 1
		}
		u := world.SpawnAIHero(ask.GetConfigId(), lv, camp, sx, sy)
		return &rpcpb.MapSpawnUnitAnswer{Ok: true, EntityId: u.EntityID, AffectedCnt: 1}, nil

	case "spawn_monster":
		u := world.SpawnMonster(ask.GetConfigId(), sx, sy)
		if u == nil {
			return &rpcpb.MapSpawnUnitAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CONFIG_NOT_FOUND)}, nil
		}
		return &rpcpb.MapSpawnUnitAnswer{Ok: true, EntityId: u.EntityID, AffectedCnt: 1}, nil

	case "clear_ai":
		cnt := world.ClearAllAIHeroes()
		return &rpcpb.MapSpawnUnitAnswer{Ok: true, AffectedCnt: cnt}, nil

	case "reset_monsters":
		cnt := world.ResetMonsters()
		return &rpcpb.MapSpawnUnitAnswer{Ok: true, AffectedCnt: cnt}, nil

	default:
		return &rpcpb.MapSpawnUnitAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_INVALID_PARAM)}, nil
	}
}

/*
功能: HandleMapTogglePvpCamp 切换玩家在竞技场/私人房内的 PVP 阵营（0自由 1红队 2蓝队）
*/
func (m *MapManager) HandleMapTogglePvpCamp(ma *mapactor.MapActor, ask *rpcpb.MapTogglePvpCampAsk) (*rpcpb.MapTogglePvpCampAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapTogglePvpCampAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u := ma.State.Engine.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapTogglePvpCampAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	camp := ask.GetCamp()
	if camp < 0 || camp > 2 {
		camp = 0
	}
	u.Camp = camp
	ma.State.Engine.NotifyUnitStatDirty(u)
	return &rpcpb.MapTogglePvpCampAnswer{Ok: true, ErrorCode: int32(clientpb.ErrorCode_OK), Camp: camp}, nil
}

/*
功能: HandleMapGasDebugSub 订阅或取消订阅指定实体的 GAS 深度调试快照
*/
func (m *MapManager) HandleMapGasDebugSub(ma *mapactor.MapActor, ask *rpcpb.MapGasDebugSubAsk) (*rpcpb.MapGasDebugSubAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapGasDebugSubAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	snap := ma.State.Engine.SetDebugSub(ask.GetPlayerId(), ask.GetTargetEntityId())
	var raw []byte
	if snap != nil {
		raw, _ = proto.Marshal(snap)
	}
	return &rpcpb.MapGasDebugSubAnswer{
		Ok:        true,
		ErrorCode: int32(clientpb.ErrorCode_OK),
		SnapRaw:   raw,
	}, nil
}

/*
功能: HandleMapChat 广播地图频道自由聊天
*/
func (m *MapManager) HandleMapChat(ma *mapactor.MapActor, ask *rpcpb.MapChatAsk) (*rpcpb.MapChatAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapChatAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	u := ma.State.Engine.GetPlayerUnit(ask.GetPlayerId())
	if u == nil {
		return &rpcpb.MapChatAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_MAP_NOT_IN_MAP)}, nil
	}
	content := strings.TrimSpace(ask.GetContent())
	maxLen := int(config.Global().ChatMaxContentLen)
	if maxLen <= 0 {
		maxLen = 128
	}
	if content == "" || len([]rune(content)) > maxLen {
		return &rpcpb.MapChatAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CONTENT_INVALID)}, nil
	}
	ma.State.Engine.Broadcast(&clientpb.MapChatPush{
		SenderPlayerId: u.PlayerID,
		SenderName:     u.Name,
		SenderHeroId:   u.HeroID,
		Content:        content,
		SentAtMs:       clock.NowMillis(),
	}, clientpb.MsgId_MAP_CHAT_PUSH)
	return &rpcpb.MapChatAnswer{Ok: true, ErrorCode: int32(clientpb.ErrorCode_OK)}, nil
}

/*
功能: HandleMapTick 驱动 MapActor 20Hz（50ms）权威世界与 GAS 技能心跳
*/
func (m *MapManager) HandleMapTick(ma *mapactor.MapActor) (*rpcpb.MapTickAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapTickAnswer{Ok: true}, nil
	}
	tickMs := int64(config.Global().MapTickMs)
	if tickMs < 20 {
		tickMs = 50
	}
	ma.State.Engine.Tick(tickMs, clock.NowMillis())
	return &rpcpb.MapTickAnswer{Ok: true}, nil
}

/*
功能: HandleMapGetMonitorDetail 返回本 MapActor 实时运行指标与实体列表（供 Insight 运维监控）
*/
func (m *MapManager) HandleMapGetMonitorDetail(ma *mapactor.MapActor, ask *rpcpb.MapGetMonitorDetailAsk) (*rpcpb.MapGetMonitorDetailAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapGetMonitorDetailAnswer{Ok: false}, nil
	}
	world := ma.State.Engine
	players, aiCnt, monCnt := world.UnitCounts()
	projCnt, fieldCnt := world.Gas.Carriers().Counts()
	summary := &rpcpb.GmActiveMapItem{
		MapKey:          world.MapKey,
		MapId:           world.MapCfg.Id,
		MapName:         ma.State.RoomTitle,
		GameNodeId:      m.appConfig.Node.ID,
		IsPrivate:       world.IsPrivate,
		AllowPvp:        world.AllowPvp,
		PlayerCount:     players,
		AiHeroCount:     aiCnt,
		MonsterCount:    monCnt,
		ProjectileCount: projCnt,
		MagicFieldCount: fieldCnt,
		CreatedAt:       ma.State.CreatedAtMs,
	}
	var entities []*rpcpb.GmMapEntityItem
	if ask.GetIncludeEntities() {
		nowMs := clock.NowMillis()
		for _, u := range world.AllUnits() {
			shield, _ := u.Attrs.ShieldTotals()
			stSnaps := u.Statuses.BuildStatusSnapshots(nowMs)
			stNames := make([]string, 0, len(stSnaps))
			for _, s := range stSnaps {
				stNames = append(stNames, fmt.Sprintf("%s×%d", s.GetName(), s.GetStacks()))
			}
			entities = append(entities, &rpcpb.GmMapEntityItem{
				EntityId:   u.EntityID,
				EntityType: u.EntityType.String(),
				PlayerId:   u.PlayerID,
				Name:       u.Name,
				HeroId:     u.HeroID,
				Level:      u.Attrs.Level(),
				Hp:         int32(math.Round(u.Attrs.HP())),
				HpMax:      int32(math.Round(u.Attrs.Get(attribute.AttrMaxHealth))),
				Mp:         int32(math.Round(u.Attrs.MP())),
				Shield:     shield,
				X:          u.X,
				Y:          u.Y,
				Alive:      u.Alive,
				Tags:       u.Tags.DirectTags(),
				Statuses:   stNames,
			})
		}
	}
	return &rpcpb.MapGetMonitorDetailAnswer{
		Ok:       true,
		Summary:  summary,
		Entities: entities,
	}, nil
}

/*
功能: HandleMapAdminControl 处理 Insight 管理员对活跃地图的运维控制（关闭私人房/清空AI/重置野怪）
*/
func (m *MapManager) HandleMapAdminControl(ma *mapactor.MapActor, ask *rpcpb.MapAdminControlAsk) (*rpcpb.MapAdminControlAnswer, error) {
	if ma.State.Engine == nil {
		return &rpcpb.MapAdminControlAnswer{Ok: false, Message: "地图实例未运行"}, nil
	}
	world := ma.State.Engine
	switch ask.GetAction() {
	case "clear_ai":
		cnt := world.ClearAllAIHeroes()
		return &rpcpb.MapAdminControlAnswer{Ok: true, Message: fmt.Sprintf("已清理 %d 名 AI 英雄", cnt)}, nil
	case "reset_monsters":
		cnt := world.ResetMonsters()
		return &rpcpb.MapAdminControlAnswer{Ok: true, Message: fmt.Sprintf("已重新刷新 %d 只野怪", cnt)}, nil
	case "close_private":
		if !ma.State.IsPrivate {
			return &rpcpb.MapAdminControlAnswer{Ok: false, Message: "公共常驻地图不可关闭"}, nil
		}
		// 异步通知房内所有玩家切回主城并关闭私人 MapActor
		for _, u := range world.AllUnits() {
			if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER && u.PlayerID > 0 {
				_ = commonactor.PostProto(playeractor.PlayerActorID{PlayerID: u.PlayerID}, &rpcpb.PlayerForceReturnCityAsk{
					FromMapKey: ma.ID.MapKey,
					Reason:     "管理员已关闭该私人演武房",
				})
			}
		}
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.ReleasePrivateMap, &rpcpb.CenterReleasePrivateMapAsk{
			RoomCode:   ma.State.RoomCode,
			GameNodeId: m.appConfig.Node.ID,
		})
		ma.Close()
		return &rpcpb.MapAdminControlAnswer{Ok: true, Message: "已关闭私人演武房"}, nil
	default:
		return &rpcpb.MapAdminControlAnswer{Ok: false, Message: "不支持的操作"}, nil
	}
}

/*
功能: HandleMapShutdown 优雅停服关闭 MapActor
*/
func (m *MapManager) HandleMapShutdown(ma *mapactor.MapActor) (*rpcpb.MapShutdownAnswer, error) {
	ma.Close()
	return &rpcpb.MapShutdownAnswer{Ok: true}, nil
}
