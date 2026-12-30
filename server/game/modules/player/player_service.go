package player

import (
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/manager"
)

/*
MMO 玩家领域对外唯一服务入口
*/
type PlayerService struct {
	playerManager *manager.PlayerManager `inject:""` //在 PlayerActor 内串行处理上线、成长、天赋、地图传送与战斗转发
}

func (s *PlayerService) Name() string { return "PlayerService" }
func (s *PlayerService) Order() int   { return di.OrderPlayer }
func (s *PlayerService) Init() error  { return nil }
func (s *PlayerService) Start() error { return nil }
func (s *PlayerService) Stop() error {
	return actor.FinalizeProto[playeractor.PlayerActorID](&rpcpb.PlayerShutdownAsk{})
}

func (s *PlayerService) CallPlayerActorOnline(playerID, sessionID int64, accountKey, clientIP string) (*rpcpb.PlayerOnlineAnswer, error) {
	return actor.CallProto[*rpcpb.PlayerOnlineAnswer](playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerOnlineAsk{
		SessionId:  sessionID,
		AccountKey: accountKey,
		ClientIp:   clientIP,
	})
}

func (s *PlayerService) PostPlayerActorOffline(playerID, sessionID int64) error {
	return actor.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerOfflineAsk{SessionId: sessionID})
}

func (s *PlayerService) PostPlayerActorClientRequest(playerID, sessionID int64, msgID, seq int32, body []byte) {
	_ = actor.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerClientRequestAsk{
		SessionId: sessionID,
		MsgId:     msgID,
		Seq:       seq,
		Body:      body,
	})
}

func (s *PlayerService) PostPlayerActorPushRaw(playerID int64, msgID int32, body []byte) {
	_ = actor.PostProto(playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerPushClientMsgAsk{MsgId: msgID, Body: body})
}

func (s *PlayerService) BroadcastPlayerActorPushRaw(msgID int32, body []byte) int32 {
	_ = actor.BroadcastProto[playeractor.PlayerActorID](&rpcpb.PlayerPushClientMsgAsk{MsgId: msgID, Body: body})
	return int32(actor.ActiveCount[playeractor.PlayerActorID]())
}

func (s *PlayerService) CallPlayerActorGmModifyGrowth(playerID int64, ask *rpcpb.PlayerGmModifyGrowthAsk) (*rpcpb.PlayerGmModifyGrowthAnswer, error) {
	return actor.CallProto[*rpcpb.PlayerGmModifyGrowthAnswer](playeractor.PlayerActorID{PlayerID: playerID}, ask)
}

func (s *PlayerService) CallPlayerActorGetSummary(playerID int64) (*rpcpb.PlayerGetSummaryAnswer, error) {
	return actor.CallProto[*rpcpb.PlayerGetSummaryAnswer](playeractor.PlayerActorID{PlayerID: playerID}, &rpcpb.PlayerGetSummaryAsk{})
}

func (s *PlayerService) SendProtoToPlayer(pa *playeractor.PlayerActor, msgID clientpb.MsgId, protoMessage proto.Message) {
	s.playerManager.SendProtoToPlayer(pa, msgID, protoMessage)
}

// ==================== ActorHandler 转发 ====================

func (s *PlayerService) HandlePlayerOnline(pa *playeractor.PlayerActor, ask *rpcpb.PlayerOnlineAsk) (*rpcpb.PlayerOnlineAnswer, error) {
	return s.playerManager.HandlePlayerOnline(pa, ask)
}
func (s *PlayerService) HandlePlayerOffline(pa *playeractor.PlayerActor, ask *rpcpb.PlayerOfflineAsk) (*rpcpb.PlayerOfflineAnswer, error) {
	return s.playerManager.HandlePlayerOffline(pa, ask)
}
func (s *PlayerService) HandlePlayerClientRequest(pa *playeractor.PlayerActor, ask *rpcpb.PlayerClientRequestAsk) (*rpcpb.PlayerClientRequestAnswer, error) {
	return s.playerManager.HandlePlayerClientRequest(pa, ask)
}
func (s *PlayerService) HandlePlayerPushClientMsg(pa *playeractor.PlayerActor, ask *rpcpb.PlayerPushClientMsgAsk) (*rpcpb.PlayerPushClientMsgAnswer, error) {
	return s.playerManager.HandlePlayerPushClientMsg(pa, ask)
}
func (s *PlayerService) HandleSyncCombatProgress(pa *playeractor.PlayerActor, ask *rpcpb.PlayerSyncCombatProgressAsk) (*rpcpb.PlayerSyncCombatProgressAnswer, error) {
	return s.playerManager.HandleSyncCombatProgress(pa, ask)
}
func (s *PlayerService) HandleForceReturnCity(pa *playeractor.PlayerActor, ask *rpcpb.PlayerForceReturnCityAsk) (*rpcpb.PlayerForceReturnCityAnswer, error) {
	return s.playerManager.HandleForceReturnCity(pa, ask)
}
func (s *PlayerService) HandleGmModifyGrowth(pa *playeractor.PlayerActor, ask *rpcpb.PlayerGmModifyGrowthAsk) (*rpcpb.PlayerGmModifyGrowthAnswer, error) {
	return s.playerManager.HandleGmModifyGrowth(pa, ask)
}
func (s *PlayerService) HandlePlayerGetSummary(pa *playeractor.PlayerActor, _ *rpcpb.PlayerGetSummaryAsk) (*rpcpb.PlayerGetSummaryAnswer, error) {
	return s.playerManager.HandlePlayerGetSummary(pa)
}
func (s *PlayerService) HandlePlayerFlushTick(pa *playeractor.PlayerActor, _ *rpcpb.PlayerFlushTickAsk) (*rpcpb.PlayerFlushTickAnswer, error) {
	return s.playerManager.HandlePlayerFlushTick(pa)
}
func (s *PlayerService) HandlePlayerShutdown(pa *playeractor.PlayerActor, _ *rpcpb.PlayerShutdownAsk) (*rpcpb.PlayerShutdownAnswer, error) {
	return s.playerManager.HandlePlayerShutdown(pa)
}

// ==================== 客户端协议 Handler 转发 ====================

func (s *PlayerService) HandleGetHeroProfile(pa *playeractor.PlayerActor) {
	s.playerManager.HandleGetHeroProfile(pa)
}
func (s *PlayerService) HandleSwitchHero(pa *playeractor.PlayerActor, req *clientpb.SwitchHeroReq) {
	s.playerManager.HandleSwitchHero(pa, req)
}
func (s *PlayerService) HandleAllocateAttr(pa *playeractor.PlayerActor, req *clientpb.AllocateAttrReq) {
	s.playerManager.HandleAllocateAttr(pa, req)
}
func (s *PlayerService) HandleLearnTalent(pa *playeractor.PlayerActor, req *clientpb.LearnTalentReq) {
	s.playerManager.HandleLearnTalent(pa, req)
}
func (s *PlayerService) HandleResetTalent(pa *playeractor.PlayerActor) {
	s.playerManager.HandleResetTalent(pa)
}
func (s *PlayerService) HandleMapEnter(pa *playeractor.PlayerActor) {
	s.playerManager.HandleMapEnter(pa)
}
func (s *PlayerService) HandleMapChangeMap(pa *playeractor.PlayerActor, req *clientpb.MapChangeMapReq) {
	s.playerManager.HandleMapChangeMap(pa, req)
}
func (s *PlayerService) HandleMapCreatePrivate(pa *playeractor.PlayerActor, req *clientpb.MapCreatePrivateReq) {
	s.playerManager.HandleMapCreatePrivate(pa, req)
}
func (s *PlayerService) HandleMapJoinPrivate(pa *playeractor.PlayerActor, req *clientpb.MapJoinPrivateReq) {
	s.playerManager.HandleMapJoinPrivate(pa, req)
}
func (s *PlayerService) HandleMapList(pa *playeractor.PlayerActor) {
	s.playerManager.HandleMapList(pa)
}
func (s *PlayerService) HandleMapMove(pa *playeractor.PlayerActor, req *clientpb.MapMoveReq) {
	s.playerManager.HandleMapMove(pa, req)
}
func (s *PlayerService) HandleMapCastAbility(pa *playeractor.PlayerActor, req *clientpb.MapCastAbilityReq) {
	s.playerManager.HandleMapCastAbility(pa, req)
}
func (s *PlayerService) HandleMapCancelAbility(pa *playeractor.PlayerActor) {
	s.playerManager.HandleMapCancelAbility(pa)
}
func (s *PlayerService) HandleMapRespawn(pa *playeractor.PlayerActor, req *clientpb.MapRespawnReq) {
	s.playerManager.HandleMapRespawn(pa, req)
}
func (s *PlayerService) HandleMapSpawnUnit(pa *playeractor.PlayerActor, req *clientpb.MapSpawnUnitReq) {
	s.playerManager.HandleMapSpawnUnit(pa, req)
}
func (s *PlayerService) HandleMapTogglePvpCamp(pa *playeractor.PlayerActor, req *clientpb.MapTogglePvpCampReq) {
	s.playerManager.HandleMapTogglePvpCamp(pa, req)
}
func (s *PlayerService) HandleMapGasDebugSub(pa *playeractor.PlayerActor, req *clientpb.MapGasDebugSubReq) {
	s.playerManager.HandleMapGasDebugSub(pa, req)
}
func (s *PlayerService) HandleMapChat(pa *playeractor.PlayerActor, req *clientpb.MapChatReq) {
	s.playerManager.HandleMapChat(pa, req)
}
