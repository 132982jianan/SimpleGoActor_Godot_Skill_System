package rpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	"simplegoactor/server/game/modules/mapscene"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
同构 MMO Game 节点对外 gRPC 接口实现（顶号、推包、时钟同步、节点负载、活跃 MapActor 与玩家运维控制）
*/
type GameRpcImpl struct {
	rpcpb.UnimplementedGameRpcServiceServer                         //gRPC 生成的默认未实现服务基类
	appConfig                               *config.AppConfig       `inject:""` //读取本节点槽位 ID
	actorManager                            *actor.ActorManager     `inject:""` //统计本节点活跃 SessionActor 与 PlayerActor 数量
	accountService                          *account.AccountService `inject:""` //执行跨节点顶号或管理踢下线
	playerService                           *player.PlayerService   `inject:""` //转发推包、玩家摘要与在线成长调整
	mapService                              *mapscene.MapService    `inject:""` //查询与管理本节点活跃 MapActor 地图实例
}

func (g *GameRpcImpl) RegisterGRPC(grpcServer *grpc.Server) {
	rpcpb.RegisterGameRpcServiceServer(grpcServer, g)
}

func (g *GameRpcImpl) KickPlayer(_ context.Context, ask *rpcpb.GameKickPlayerAsk) (*rpcpb.GameKickPlayerAnswer, error) {
	if ask.GetAccountKey() != "" {
		_, _ = g.accountService.CallAccountActorKick(ask.GetAccountKey(), &rpcpb.AccountKickInternalAsk{
			TargetSessionId: ask.GetSessionId(),
			LogoutReason:    ask.GetLogoutReason(),
			Message:         ask.GetMessage(),
		})
	} else if ask.GetSessionId() > 0 {
		_ = actor.PostProto(sessionactor.SessionActorID{SessionID: ask.GetSessionId()}, &rpcpb.SessionForceCloseAsk{
			LogoutReason: ask.GetLogoutReason(),
			Message:      ask.GetMessage(),
		})
	}
	return &rpcpb.GameKickPlayerAnswer{Ok: true, Message: "ok"}, nil
}

func (g *GameRpcImpl) PushClientMsg(_ context.Context, ask *rpcpb.GamePushClientMsgAsk) (*rpcpb.GamePushClientMsgAnswer, error) {
	if ask.GetBroadcast() {
		count := g.playerService.BroadcastPlayerActorPushRaw(ask.GetMsgId(), ask.GetBody())
		return &rpcpb.GamePushClientMsgAnswer{Ok: true, PushedCount: count}, nil
	}
	pushed := int32(0)
	for _, targetPlayerID := range ask.GetPlayerIds() {
		if targetPlayerID <= 0 {
			continue
		}
		g.playerService.PostPlayerActorPushRaw(targetPlayerID, ask.GetMsgId(), ask.GetBody())
		pushed++
	}
	return &rpcpb.GamePushClientMsgAnswer{Ok: true, PushedCount: pushed}, nil
}

func (g *GameRpcImpl) SyncClockOffset(_ context.Context, ask *rpcpb.GameSyncClockOffsetAsk) (*rpcpb.GameSyncClockOffsetAnswer, error) {
	clock.SetOffsetMillis(ask.GetOffsetMs())
	nowMs := clock.NowMillis()
	if bodyBytes, err := proto.Marshal(&clientpb.ClockSyncPush{
		ServerTimeMs: nowMs,
		OffsetMs:     ask.GetOffsetMs(),
	}); err == nil {
		g.playerService.BroadcastPlayerActorPushRaw(int32(clientpb.MsgId_CLOCK_SYNC_PUSH), bodyBytes)
	}
	return &rpcpb.GameSyncClockOffsetAnswer{Ok: true, ServerTimeMs: nowMs}, nil
}

func (g *GameRpcImpl) GetNodeStats(_ context.Context, _ *rpcpb.GameGetNodeStatsAsk) (*rpcpb.GameGetNodeStatsAnswer, error) {
	return &rpcpb.GameGetNodeStatsAnswer{
		NodeId:         g.appConfig.Node.ID,
		OnlineSessions: int32(actor.ActiveCountWith[sessionactor.SessionActorID](g.actorManager)),
		OnlinePlayers:  int32(actor.ActiveCountWith[playeractor.PlayerActorID](g.actorManager)),
		ActiveMaps:     g.mapService.ActiveMapCount(),
		ServerTimeMs:   clock.NowMillis(),
	}, nil
}

func (g *GameRpcImpl) GmGetPlayerSummary(_ context.Context, ask *rpcpb.GameGmGetPlayerSummaryAsk) (*rpcpb.GameGmGetPlayerSummaryAnswer, error) {
	ans, err := g.playerService.CallPlayerActorGetSummary(ask.GetPlayerId())
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.GameGmGetPlayerSummaryAnswer{Ok: false}, nil
	}
	return &rpcpb.GameGmGetPlayerSummaryAnswer{
		Ok:               true,
		PlayerId:         ans.GetPlayerId(),
		AccountKey:       ans.GetAccountKey(),
		Nickname:         ans.GetNickname(),
		HeroId:           ans.GetHeroId(),
		Level:            ans.GetLevel(),
		Exp:              ans.GetExp(),
		FreeAttrPoints:   ans.GetFreeAttrPoints(),
		FreeTalentPoints: ans.GetFreeTalentPoints(),
		CurrentMapId:     ans.GetCurrentMapId(),
		CurrentMapKey:    ans.GetCurrentMapKey(),
		Online:           ans.GetOnline(),
		UpdatedAt:        ans.GetUpdatedAt(),
	}, nil
}

func (g *GameRpcImpl) GmModifyPlayerGrowth(_ context.Context, ask *rpcpb.GameGmModifyPlayerGrowthAsk) (*rpcpb.GameGmModifyPlayerGrowthAnswer, error) {
	ans, err := g.playerService.CallPlayerActorGmModifyGrowth(ask.GetPlayerId(), &rpcpb.PlayerGmModifyGrowthAsk{
		LevelDelta:        ask.GetLevelDelta(),
		AttrPointsDelta:   ask.GetAttrPointsDelta(),
		TalentPointsDelta: ask.GetTalentPointsDelta(),
		SwitchHeroId:      ask.GetSwitchHeroId(),
		TeleportMapId:     ask.GetTeleportMapId(),
		Operator:          ask.GetOperator(),
		Reason:            ask.GetReason(),
	})
	if err != nil || ans == nil {
		return &rpcpb.GameGmModifyPlayerGrowthAnswer{Ok: false, Message: "在线玩家调度失败"}, nil
	}
	return &rpcpb.GameGmModifyPlayerGrowthAnswer{
		Ok:              ans.GetOk(),
		Message:         ans.GetMessage(),
		NewLevel:        ans.GetNewLevel(),
		NewAttrPoints:   ans.GetNewAttrPoints(),
		NewTalentPoints: ans.GetNewTalentPoints(),
		NewHeroId:       ans.GetNewHeroId(),
		NewMapId:        ans.GetNewMapId(),
	}, nil
}

func (g *GameRpcImpl) GmListActiveMaps(_ context.Context, _ *rpcpb.GameGmListActiveMapsAsk) (*rpcpb.GameGmListActiveMapsAnswer, error) {
	return &rpcpb.GameGmListActiveMapsAnswer{
		Maps: g.mapService.ListActiveMapSummaries(),
	}, nil
}

func (g *GameRpcImpl) GmGetMapDetail(_ context.Context, ask *rpcpb.GameGmGetMapDetailAsk) (*rpcpb.GameGmGetMapDetailAnswer, error) {
	ans, err := g.mapService.CallMapMonitorDetail(ask.GetMapKey(), true)
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.GameGmGetMapDetailAnswer{Ok: false}, nil
	}
	return &rpcpb.GameGmGetMapDetailAnswer{
		Ok:       true,
		Summary:  ans.GetSummary(),
		Entities: ans.GetEntities(),
	}, nil
}

func (g *GameRpcImpl) GmControlMap(_ context.Context, ask *rpcpb.GameGmControlMapAsk) (*rpcpb.GameGmControlMapAnswer, error) {
	ans, err := g.mapService.CallMapAdminControl(ask.GetMapKey(), &rpcpb.MapAdminControlAsk{
		Action:   ask.GetAction(),
		Operator: ask.GetOperator(),
		Reason:   ask.GetReason(),
	})
	if err != nil || ans == nil {
		return &rpcpb.GameGmControlMapAnswer{Ok: false, Message: "控制地图失败"}, nil
	}
	return &rpcpb.GameGmControlMapAnswer{
		Ok:      ans.GetOk(),
		Message: ans.GetMessage(),
	}, nil
}
