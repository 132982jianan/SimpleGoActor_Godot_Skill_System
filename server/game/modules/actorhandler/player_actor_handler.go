package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
Game 节点 PlayerActor 消息注册器（实现 di.ActorHandler）
*/
type PlayerActorHandler struct {
	playerService *player.PlayerService `inject:""` //处理玩家上下线、业务分发、成长同步、地图传送与运维调参
}

/*
功能: RegisterActorHandlers 注册 PlayerActor 全部邮箱消息处理器
*/
func (playerActorHandler *PlayerActorHandler) RegisterActorHandlers() {
	playerBuilder := actor.Serve[playeractor.PlayerActorID, *playeractor.PlayerActorState]()

	/***************玩家请求***************/

	//功能：（Game.AccountActor -> Game.PlayerActor）玩家登录上线加载 MMO 档案。
	actor.ProtoRequestSpawn[*rpcpb.PlayerOnlineAsk, *rpcpb.PlayerOnlineAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerOnline)

	//功能：（Game.SessionActor -> Game.PlayerActor）分发已认证玩家的英雄、天赋、地图与 GAS 战斗请求。
	actor.ProtoRequest[*rpcpb.PlayerClientRequestAsk, *rpcpb.PlayerClientRequestAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerClientRequest)

	/***************非玩家请求***************/

	//功能：（Game.AccountActor -> Game.PlayerActor）会话断开时退出当前 MapActor、导出长效 Status 并刷盘。
	actor.ProtoRequest[*rpcpb.PlayerOfflineAsk, *rpcpb.PlayerOfflineAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerOffline)

	//功能：（Game.GameRpcImpl -> Game.PlayerActor）接收远端或后台推送的下行消息并转发至 SessionActor。
	actor.ProtoRequest[*rpcpb.PlayerPushClientMsgAsk, *rpcpb.PlayerPushClientMsgAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerPushClientMsg)

	//功能：（Game.MapActor -> Game.PlayerActor）单向异步同步击杀经验、战绩、升级与坐标。
	actor.ProtoRequest[*rpcpb.PlayerSyncCombatProgressAsk, *rpcpb.PlayerSyncCombatProgressAnswer](playerBuilder, playerActorHandler.playerService.HandleSyncCombatProgress)

	//功能：（Game.MapActor -> Game.PlayerActor）私人演武房被关闭后异步切回圣光主城。
	actor.ProtoRequest[*rpcpb.PlayerForceReturnCityAsk, *rpcpb.PlayerForceReturnCityAnswer](playerBuilder, playerActorHandler.playerService.HandleForceReturnCity)

	//功能：（Game.GameRpcImpl -> Game.PlayerActor）Insight 后台在线调整玩家等级/属性点/天赋点/英雄或强制传送。
	actor.ProtoRequestSpawn[*rpcpb.PlayerGmModifyGrowthAsk, *rpcpb.PlayerGmModifyGrowthAnswer](playerBuilder, playerActorHandler.playerService.HandleGmModifyGrowth)

	//功能：（Game.GameRpcImpl -> Game.PlayerActor）Insight 后台查询在线玩家实时内存摘要。
	actor.ProtoRequest[*rpcpb.PlayerGetSummaryAsk, *rpcpb.PlayerGetSummaryAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerGetSummary)

	//功能：（Game.PlayerActor.Tick -> Game.PlayerActor）周期脏数据自动落盘。
	actor.ProtoRequest[*rpcpb.PlayerFlushTickAsk, *rpcpb.PlayerFlushTickAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerFlushTick)

	//功能：（Game.PlayerService.Stop -> Game.PlayerActor）优雅停服强制刷盘并退出玩家 Actor。
	actor.ProtoRequest[*rpcpb.PlayerShutdownAsk, *rpcpb.PlayerShutdownAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerShutdown)
}
