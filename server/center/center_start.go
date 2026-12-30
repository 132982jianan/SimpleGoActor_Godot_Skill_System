package center

import (
	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/mapdir"
	mapdirmgr "simplegoactor/server/center/modules/mapdir/manager"
	"simplegoactor/server/center/modules/onlineroute"
	onlineroutemgr "simplegoactor/server/center/modules/onlineroute/manager"
	centerrpc "simplegoactor/server/center/modules/rpc"
	"simplegoactor/server/common/di"
)

/*
功能: Init 统一注册 Center 全局协调服全部单例到 DI 容器（零 init()）
*/
func Init(container *di.Container) {
	container.Provide(
		////////// 1. 全局私人演武房目录路由领域（2）//////////
		&mapdirmgr.MapDirectoryManager{}, //在唯一 MapDirectoryActor 内无锁分配 6 位房号与路由查询
		&mapdir.MapDirectoryService{},    //全局地图目录对外唯一服务入口

		////////// 2. 全服在线路由与跨 Game 顶号仲裁领域（2）//////////
		&onlineroutemgr.OnlineRouteManager{}, //在唯一 OnlineRouteActor 内维护全服玩家在线位置与跨节点互踢
		&onlineroute.OnlineRouteService{},    //全服在线路由对外唯一服务入口

		////////// 3. 本节点全部 ActorHandler 注册器（2）//////////
		&actorhandler.MapDirectoryActorHandler{}, //向 ActorManager 绑定 MapDirectoryActor 邮箱消息处理器
		&actorhandler.OnlineRouteActorHandler{},  //向 ActorManager 绑定 OnlineRouteActor 邮箱消息处理器

		////////// 4. 对外 gRPC 服务（1）//////////
		&centerrpc.CenterRpcImpl{}, //Center 全局协调服对外 gRPC 接口实现
	)
}
