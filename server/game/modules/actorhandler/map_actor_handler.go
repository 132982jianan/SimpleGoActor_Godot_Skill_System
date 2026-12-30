package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/mapscene"
	mapactor "simplegoactor/server/game/modules/mapscene/actor"
)

/*
Game 节点 MapActor 消息注册器（实现 di.ActorHandler）
*/
type MapActorHandler struct {
	mapService *mapscene.MapService `inject:""` //处理单个 MMO 地图或私人演武房的全部无锁场景与 GAS 战斗操作
}

/*
功能: RegisterActorHandlers 注册 MapActor 全部邮箱消息处理器（每操作独立 Ask/Answer，零 OpType 大 switch）
*/
func (h *MapActorHandler) RegisterActorHandlers() {
	b := actor.Serve[mapactor.MapActorID, *mapactor.MapActorState]()

	/***************玩家请求***************/

	//功能：（PlayerActor -> MapActor）玩家进图或跨服落地进入场景。
	actor.ProtoRequestSpawn[*rpcpb.MapPlayerEnterAsk, *rpcpb.MapPlayerEnterAnswer](b, h.mapService.HandlePlayerEnter)

	//功能：（PlayerActor -> MapActor）玩家离图并导出持久化长效 Status。
	actor.ProtoRequest[*rpcpb.MapPlayerLeaveAsk, *rpcpb.MapPlayerLeaveAnswer](b, h.mapService.HandlePlayerLeave)

	//功能：（PlayerActor -> MapActor）玩家实时移动输入校验与状态同步。
	actor.ProtoRequest[*rpcpb.MapPlayerMoveAsk, *rpcpb.MapPlayerMoveAnswer](b, h.mapService.HandlePlayerMove)

	//功能：（PlayerActor -> MapActor）玩家释放 GAS 技能（普攻/连击/弹道/开关/献祭/魔法场）。
	actor.ProtoRequest[*rpcpb.MapCastAbilityAsk, *rpcpb.MapCastAbilityAnswer](b, h.mapService.HandleCastAbility)

	//功能：（PlayerActor -> MapActor）玩家主动取消正在执行的行为树技能。
	actor.ProtoRequest[*rpcpb.MapCancelAbilityAsk, *rpcpb.MapCancelAbilityAnswer](b, h.mapService.HandleCancelAbility)

	//功能：（PlayerActor -> MapActor）阵亡玩家复活。
	actor.ProtoRequest[*rpcpb.MapPlayerRespawnAsk, *rpcpb.MapPlayerRespawnAnswer](b, h.mapService.HandlePlayerRespawn)

	//功能：（PlayerActor -> MapActor）同步英雄切换、等级成长、属性加点与天赋修饰器。
	actor.ProtoRequest[*rpcpb.MapPlayerSyncGrowthAsk, *rpcpb.MapPlayerSyncGrowthAnswer](b, h.mapService.HandleSyncGrowth)

	//功能：（PlayerActor -> MapActor）竞技场/私人房召唤或清空 AI 英雄陪练与野怪。
	actor.ProtoRequest[*rpcpb.MapSpawnUnitAsk, *rpcpb.MapSpawnUnitAnswer](b, h.mapService.HandleSpawnUnit)

	//功能：（PlayerActor -> MapActor）切换 PVP 阵营（自由/红队/蓝队）。
	actor.ProtoRequest[*rpcpb.MapTogglePvpCampAsk, *rpcpb.MapTogglePvpCampAnswer](b, h.mapService.HandleTogglePvpCamp)

	//功能：（PlayerActor -> MapActor）订阅或取消订阅实体的 GAS 深度调试面板。
	actor.ProtoRequest[*rpcpb.MapGasDebugSubAsk, *rpcpb.MapGasDebugSubAnswer](b, h.mapService.HandleGasDebugSub)

	//功能：（PlayerActor -> MapActor）广播地图频道聊天。
	actor.ProtoRequest[*rpcpb.MapChatAsk, *rpcpb.MapChatAnswer](b, h.mapService.HandleMapChat)

	/***************非玩家请求***************/

	//功能：（MapActor.Ticker -> MapActor）20Hz（50ms）权威场景与 GAS 引擎心跳。
	actor.ProtoRequest[*rpcpb.MapTickAsk, *rpcpb.MapTickAnswer](b, h.mapService.HandleMapTick)

	//功能：（MapService/Insight -> MapActor）预热公共地图与采集运维监控明细。
	actor.ProtoRequestSpawn[*rpcpb.MapGetMonitorDetailAsk, *rpcpb.MapGetMonitorDetailAnswer](b, h.mapService.HandleMapMonitorDetail)

	//功能：（Insight -> MapActor）运维控制单个地图实例（关闭私人房/清AI/重置野怪）。
	actor.ProtoRequest[*rpcpb.MapAdminControlAsk, *rpcpb.MapAdminControlAnswer](b, h.mapService.HandleMapAdminControl)

	//功能：（MapService.Stop -> MapActor）优雅停服关闭 MapActor。
	actor.ProtoRequest[*rpcpb.MapShutdownAsk, *rpcpb.MapShutdownAnswer](b, h.mapService.HandleMapShutdown)
}
