package mapdir

import (
	"simplegoactor/server/center/modules/mapdir/actor"
	"simplegoactor/server/center/modules/mapdir/manager"
	commonactor "simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
全局私人演武房目录对外唯一服务入口
*/
type MapDirectoryService struct {
	mapDirectoryManager *manager.MapDirectoryManager `inject:""` //在 MapDirectoryActor 内执行房号分配、查询与回收
}

/*
功能: Name 返回服务名称
*/
func (mapDirectoryService *MapDirectoryService) Name() string {
	return "MapDirectoryService"
}

/*
功能: Order 返回业务服务启动优先级
*/
func (mapDirectoryService *MapDirectoryService) Order() int {
	return di.OrderBusiness
}

/*
功能: Init 无额外初始化
*/
func (mapDirectoryService *MapDirectoryService) Init() error {
	return nil
}

/*
功能: Start 无额外启动动作
*/
func (mapDirectoryService *MapDirectoryService) Start() error {
	return nil
}

/*
功能: Stop 停服时优雅关闭全局 MapDirectoryActor
*/
func (mapDirectoryService *MapDirectoryService) Stop() error {
	_, _ = commonactor.CallProto[*rpcpb.CenterActorShutdownAnswer](
		actor.MapDirectoryActorID{SingletonID: actor.MapDirectorySingletonID},
		&rpcpb.CenterActorShutdownAsk{},
	)
	return nil
}

/*
功能: CallAllocPrivateMap 向 MapDirectoryActor 请求分配 6 位私人房号
*/
func (mapDirectoryService *MapDirectoryService) CallAllocPrivateMap(ask *rpcpb.CenterAllocPrivateMapAsk) (*rpcpb.CenterAllocPrivateMapAnswer, error) {
	return commonactor.CallProto[*rpcpb.CenterAllocPrivateMapAnswer](
		actor.MapDirectoryActorID{SingletonID: actor.MapDirectorySingletonID},
		ask,
	)
}

/*
功能: CallQueryPrivateMap 查询私人房路由
*/
func (mapDirectoryService *MapDirectoryService) CallQueryPrivateMap(ask *rpcpb.CenterQueryPrivateMapAsk) (*rpcpb.CenterQueryPrivateMapAnswer, error) {
	return commonactor.CallProto[*rpcpb.CenterQueryPrivateMapAnswer](
		actor.MapDirectoryActorID{SingletonID: actor.MapDirectorySingletonID},
		ask,
	)
}

/*
功能: CallReleasePrivateMap 释放私人房路由
*/
func (mapDirectoryService *MapDirectoryService) CallReleasePrivateMap(ask *rpcpb.CenterReleasePrivateMapAsk) (*rpcpb.CenterReleasePrivateMapAnswer, error) {
	return commonactor.CallProto[*rpcpb.CenterReleasePrivateMapAnswer](
		actor.MapDirectoryActorID{SingletonID: actor.MapDirectorySingletonID},
		ask,
	)
}

/*
功能: CallListPrivateMaps 查询全服活跃私人房列表
*/
func (mapDirectoryService *MapDirectoryService) CallListPrivateMaps(ask *rpcpb.CenterListPrivateMapsAsk) (*rpcpb.CenterListPrivateMapsAnswer, error) {
	return commonactor.CallProto[*rpcpb.CenterListPrivateMapsAnswer](
		actor.MapDirectoryActorID{SingletonID: actor.MapDirectorySingletonID},
		ask,
	)
}

/*
功能: HandleAllocPrivateMap 转发房号分配请求至管理器
*/
func (mapDirectoryService *MapDirectoryService) HandleAllocPrivateMap(dirActor *actor.MapDirectoryActor, ask *rpcpb.CenterAllocPrivateMapAsk) (*rpcpb.CenterAllocPrivateMapAnswer, error) {
	return mapDirectoryService.mapDirectoryManager.HandleAllocPrivateMap(dirActor, ask)
}

/*
功能: HandleQueryPrivateMap 转发路由查询请求至管理器
*/
func (mapDirectoryService *MapDirectoryService) HandleQueryPrivateMap(dirActor *actor.MapDirectoryActor, ask *rpcpb.CenterQueryPrivateMapAsk) (*rpcpb.CenterQueryPrivateMapAnswer, error) {
	return mapDirectoryService.mapDirectoryManager.HandleQueryPrivateMap(dirActor, ask)
}

/*
功能: HandleReleasePrivateMap 转发路由释放请求至管理器
*/
func (mapDirectoryService *MapDirectoryService) HandleReleasePrivateMap(dirActor *actor.MapDirectoryActor, ask *rpcpb.CenterReleasePrivateMapAsk) (*rpcpb.CenterReleasePrivateMapAnswer, error) {
	return mapDirectoryService.mapDirectoryManager.HandleReleasePrivateMap(dirActor, ask)
}

/*
功能: HandleListPrivateMaps 转发活跃私人房分页查询至管理器
*/
func (mapDirectoryService *MapDirectoryService) HandleListPrivateMaps(dirActor *actor.MapDirectoryActor, ask *rpcpb.CenterListPrivateMapsAsk) (*rpcpb.CenterListPrivateMapsAnswer, error) {
	return mapDirectoryService.mapDirectoryManager.HandleListPrivateMaps(dirActor, ask)
}

/*
功能: HandleShutdown 转发优雅停服至管理器
*/
func (mapDirectoryService *MapDirectoryService) HandleShutdown(dirActor *actor.MapDirectoryActor, _ *rpcpb.CenterActorShutdownAsk) (*rpcpb.CenterActorShutdownAnswer, error) {
	return mapDirectoryService.mapDirectoryManager.HandleShutdown(dirActor)
}
