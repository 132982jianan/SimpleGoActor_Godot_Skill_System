package manager

import (
	"fmt"
	"strconv"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player/model"
)

/*
Insight MMO 玩家查档与在线成长/英雄/传送调参管理器
*/
type PlayerAdminManager struct {
	authService *auth.AuthService `inject:""` //记录玩家成长调整关键操作审计日志
}

/*
功能: HandleSearchPlayers 按玩家 ID、账号名或昵称检索 MMO 玩家档案并查询实时在线位置
*/
func (playerAdminManager *PlayerAdminManager) HandleSearchPlayers(rawKeyword string) ([]model.PlayerSummaryItem, error) {
	if mongo.Db.DbPlayer == nil {
		return nil, httputil.ServiceUnavailable("player db unavailable")
	}
	keyword := strings.TrimSpace(rawKeyword)
	schema := mongo.Schema[db.DbPlayer]()

	var docs []*db.DbPlayer
	var err error
	if keyword == "" {
		docs, err = mongo.Db.DbPlayer.FindMany(mongo.All[db.DbPlayer](), mongo.SortBy(mongo.Desc(schema, &schema.UpdatedAt)), 50)
	} else if parsedID, parseErr := strconv.ParseInt(keyword, 10, 64); parseErr == nil && parsedID > 0 {
		if singleDoc, findErr := mongo.Db.DbPlayer.FindOne(parsedID); findErr == nil && singleDoc != nil {
			docs = []*db.DbPlayer{singleDoc}
		}
	} else {
		docs, err = mongo.Db.DbPlayer.FindMany(
			mongo.Or(
				mongo.Eq(schema, &schema.AccountKey, keyword),
				mongo.Eq(schema, &schema.LoginName, keyword),
				mongo.Eq(schema, &schema.Nickname, keyword),
			),
			mongo.SortBy(mongo.Desc(schema, &schema.UpdatedAt)),
			50,
		)
	}
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	results := make([]model.PlayerSummaryItem, 0, len(docs))
	for _, doc := range docs {
		item := model.PlayerSummaryItem{
			PlayerID:         doc.PlayerID,
			AccountKey:       doc.AccountKey,
			LoginType:        doc.LoginType,
			LoginName:        doc.LoginName,
			Nickname:         doc.Nickname,
			HeroID:           doc.HeroID,
			Level:            doc.Level,
			Exp:              doc.Exp,
			FreeAttrPoints:   doc.FreeAttrPoints,
			FreeTalentPoints: doc.FreeTalentPoints,
			CurrentMapID:     doc.CurrentMapID,
			CurrentMapKey:    doc.CurrentMapKey,
			PvpKills:         doc.PvpKills,
			MonsterKills:     doc.MonsterKills,
			ClientIP:         doc.ClientIP,
			UpdatedAt:        doc.UpdatedAt,
		}
		if rpc.HasDefaultCluster() {
			if onlineAns, qErr := rpc.CallCenter(rpcpb.CenterRpcServiceClient.QueryOnlinePlayer, &rpcpb.CenterQueryOnlineAsk{
				PlayerId: doc.PlayerID,
			}); qErr == nil && onlineAns != nil && onlineAns.GetOnline() {
				item.Online = true
				item.GameNodeID = onlineAns.GetGameNodeId()
				if liveAns, lErr := rpc.CallGame(onlineAns.GetGameNodeId(), rpcpb.GameRpcServiceClient.GmGetPlayerSummary, &rpcpb.GameGmGetPlayerSummaryAsk{
					PlayerId: doc.PlayerID,
				}); lErr == nil && liveAns != nil && liveAns.GetOk() {
					item.HeroID = liveAns.GetHeroId()
					item.Level = liveAns.GetLevel()
					item.Exp = liveAns.GetExp()
					item.FreeAttrPoints = liveAns.GetFreeAttrPoints()
					item.FreeTalentPoints = liveAns.GetFreeTalentPoints()
					item.CurrentMapID = liveAns.GetCurrentMapId()
					item.CurrentMapKey = liveAns.GetCurrentMapKey()
					item.UpdatedAt = liveAns.GetUpdatedAt()
				}
			}
		}
		results = append(results, item)
	}
	return results, nil
}

/*
功能: HandleModifyGrowth 给指定 MMO 玩家调整等级、属性点、天赋点、切换英雄或强制传送（在线实时生效推包，离线直接落盘）
*/
func (playerAdminManager *PlayerAdminManager) HandleModifyGrowth(
	principal *httputil.AdminPrincipal,
	remoteIP string,
	req *model.PlayerModifyGrowthRequest,
) (map[string]any, error) {
	if req == nil || req.PlayerID <= 0 {
		return nil, httputil.BadRequest("playerId 必须为正整数")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员后台成长调整"
	}

	// 1. 若玩家在线则路由至所在同构 Game/Cross 节点 PlayerActor 实时生效
	if rpc.HasDefaultCluster() {
		if onlineAns, qErr := rpc.CallCenter(rpcpb.CenterRpcServiceClient.QueryOnlinePlayer, &rpcpb.CenterQueryOnlineAsk{
			PlayerId: req.PlayerID,
		}); qErr == nil && onlineAns != nil && onlineAns.GetOnline() && onlineAns.GetGameNodeId() > 0 {
			rpcAns, rpcErr := rpc.CallGame(onlineAns.GetGameNodeId(), rpcpb.GameRpcServiceClient.GmModifyPlayerGrowth, &rpcpb.GameGmModifyPlayerGrowthAsk{
				PlayerId:          req.PlayerID,
				LevelDelta:        req.LevelDelta,
				AttrPointsDelta:   req.AttrPointsDelta,
				TalentPointsDelta: req.TalentPointsDelta,
				SwitchHeroId:      req.SwitchHeroID,
				TeleportMapId:     req.TeleportMapID,
				Operator:          principal.Username,
				Reason:            reason,
			})
			if rpcErr != nil || rpcAns == nil || !rpcAns.GetOk() {
				msg := "在线玩家成长调整失败"
				if rpcAns != nil && rpcAns.GetMessage() != "" {
					msg = rpcAns.GetMessage()
				}
				return nil, httputil.BadRequest(msg)
			}
			playerAdminManager.authService.RecordAuditLog(
				principal.Username, "player", "player.growth",
				fmt.Sprintf("player:%d", req.PlayerID),
				fmt.Sprintf("online lv=%d attr=%d talent=%d hero=%d map=%d reason=%s", rpcAns.GetNewLevel(), rpcAns.GetNewAttrPoints(), rpcAns.GetNewTalentPoints(), rpcAns.GetNewHeroId(), rpcAns.GetNewMapId(), reason),
				true, "ok", remoteIP,
			)
			return map[string]any{
				"playerId":        req.PlayerID,
				"online":          true,
				"newLevel":        rpcAns.GetNewLevel(),
				"newAttrPoints":   rpcAns.GetNewAttrPoints(),
				"newTalentPoints": rpcAns.GetNewTalentPoints(),
				"newHeroId":       rpcAns.GetNewHeroId(),
				"newMapId":        rpcAns.GetNewMapId(),
				"message":         rpcAns.GetMessage(),
			}, nil
		}
	}

	// 2. 离线玩家直接更新 MongoDB db_player
	if mongo.Db.DbPlayer == nil {
		return nil, httputil.ServiceUnavailable("player db unavailable")
	}
	doc, err := mongo.Db.DbPlayer.FindOne(req.PlayerID)
	if err != nil || doc == nil {
		return nil, httputil.NotFound("未找到该玩家档案")
	}
	maxLv := config.Global().MaxLevel
	if maxLv <= 0 {
		maxLv = 30
	}
	nextLv := doc.Level + req.LevelDelta
	if nextLv < 1 {
		nextLv = 1
	}
	if nextLv > maxLv {
		nextLv = maxLv
	}
	doc.Level = nextLv
	doc.FreeAttrPoints += req.AttrPointsDelta
	if doc.FreeAttrPoints < 0 {
		doc.FreeAttrPoints = 0
	}
	doc.FreeTalentPoints += req.TalentPointsDelta
	if doc.FreeTalentPoints < 0 {
		doc.FreeTalentPoints = 0
	}
	if req.SwitchHeroID > 0 && config.Tables().TbHeroConfig.Get(req.SwitchHeroID) != nil {
		doc.HeroID = req.SwitchHeroID
	}
	if req.TeleportMapID > 0 && config.Tables().TbMapConfig.Get(req.TeleportMapID) != nil {
		doc.CurrentMapID = req.TeleportMapID
		doc.CurrentMapKey = ""
	}
	doc.UpdatedAt = clock.NowMillis()
	if err := mongo.Db.DbPlayer.Replace(doc.PlayerID, doc); err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	playerAdminManager.authService.RecordAuditLog(
		principal.Username, "player", "player.growth",
		fmt.Sprintf("player:%d", req.PlayerID),
		fmt.Sprintf("offline lv=%d attr=%d talent=%d hero=%d reason=%s", doc.Level, doc.FreeAttrPoints, doc.FreeTalentPoints, doc.HeroID, reason),
		true, "ok", remoteIP,
	)
	return map[string]any{
		"playerId":        req.PlayerID,
		"online":          false,
		"newLevel":        doc.Level,
		"newAttrPoints":   doc.FreeAttrPoints,
		"newTalentPoints": doc.FreeTalentPoints,
		"newHeroId":       doc.HeroID,
		"newMapId":        doc.CurrentMapID,
	}, nil
}
