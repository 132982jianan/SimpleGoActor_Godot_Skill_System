package actorhandler

import (
	"simplegoactor/server/center/modules/mapdir"
	mapdiractor "simplegoactor/server/center/modules/mapdir/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点 MapDirectoryActor 消息注册器（实现 di.ActorHandler）
*/
type MapDirectoryActorHandler struct {
	mapDirectoryService *mapdir.MapDirectoryService `inject:""` //处理私人演武房 6 位房号分配、查询、释放与列表
}

/*
功能: RegisterActorHandlers 注册 MapDirectoryActor 全部邮箱消息处理器
*/
func (mapDirectoryActorHandler *MapDirectoryActorHandler) RegisterActorHandlers() {
	dirBuilder := actor.Serve[mapdiractor.MapDirectoryActorID, *mapdiractor.MapDirectoryActorState]()

	//功能：（Game -> Center.MapDirectoryActor）分配全局唯一 6 位私人演武房房号。
	actor.ProtoRequestSpawn[*rpcpb.CenterAllocPrivateMapAsk, *rpcpb.CenterAllocPrivateMapAnswer](
		dirBuilder, mapDirectoryActorHandler.mapDirectoryService.HandleAllocPrivateMap)

	//功能：（Game -> Center.MapDirectoryActor）查询指定 6 位私人演武房所在同构 Game 节点。
	actor.ProtoRequestSpawn[*rpcpb.CenterQueryPrivateMapAsk, *rpcpb.CenterQueryPrivateMapAnswer](
		dirBuilder, mapDirectoryActorHandler.mapDirectoryService.HandleQueryPrivateMap)

	//功能：（Game -> Center.MapDirectoryActor）私人演武房关闭后释放房号路由。
	actor.ProtoRequestSpawn[*rpcpb.CenterReleasePrivateMapAsk, *rpcpb.CenterReleasePrivateMapAnswer](
		dirBuilder, mapDirectoryActorHandler.mapDirectoryService.HandleReleasePrivateMap)

	//功能：（Game/Insight -> Center.MapDirectoryActor）分页列出全服活跃私人演武房列表。
	actor.ProtoRequestSpawn[*rpcpb.CenterListPrivateMapsAsk, *rpcpb.CenterListPrivateMapsAnswer](
		dirBuilder, mapDirectoryActorHandler.mapDirectoryService.HandleListPrivateMaps)

	//功能：（Center.MapDirectoryService.Stop -> Center.MapDirectoryActor）优雅停服关闭全局目录 Actor。
	actor.ProtoRequest[*rpcpb.CenterActorShutdownAsk, *rpcpb.CenterActorShutdownAnswer](
		dirBuilder, mapDirectoryActorHandler.mapDirectoryService.HandleShutdown)
}
