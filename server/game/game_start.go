package game

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	accounthandler "simplegoactor/server/game/modules/account/handler"
	accountmgr "simplegoactor/server/game/modules/account/manager"
	"simplegoactor/server/game/modules/actorhandler"
	"simplegoactor/server/game/modules/mapscene"
	mapscenehandler "simplegoactor/server/game/modules/mapscene/handler"
	mapscenemgr "simplegoactor/server/game/modules/mapscene/manager"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	playerhandler "simplegoactor/server/game/modules/player/handler"
	playermgr "simplegoactor/server/game/modules/player/manager"
	gamerpc "simplegoactor/server/game/modules/rpc"
	"simplegoactor/server/game/modules/session"
	sessionhandler "simplegoactor/server/game/modules/session/handler"
	sessionmgr "simplegoactor/server/game/modules/session/manager"
)

/*
功能: Init 统一注册同构 MMO Game 节点（normal / cross 共用）全部单例与客户端协议路由到 DI 容器（零 init()）
*/
func Init(container *di.Container) {
	dispatcher := &network.ClientMsgDispatcher{}

	container.Provide(
		////////// 1. 网络网关与客户端协议分发器（2）//////////
		dispatcher,                 //客户端上行协议 MsgId -> Handler 路由分发器
		&network.WSServerService{}, //WebSocket 长连接监听网关（RSA 握手 + AES 加密帧编解码）

		////////// 2. 会话、账号、玩家与 MMO 地图 GAS 场景领域（8）//////////
		&sessionmgr.SessionManager{}, //管理在线连接状态、心跳、加密收发包与强制踢下线
		&session.SessionService{},    //客户端会话 SessionActor 对外唯一服务入口
		&mapscenemgr.MapManager{},    //在 MapActor 内无锁运行 20Hz MMO 世界与老李 GAS 技能引擎
		&mapscene.MapService{},       //MMO 地图与私人演武房 MapActor 对外唯一服务入口
		&playermgr.PlayerManager{},   //在 PlayerActor 内处理档案、英雄切换、加点、天赋与本服/跨服传送
		&player.PlayerService{},      //玩家 PlayerActor 对外唯一服务入口
		&accountmgr.AccountManager{}, //在 AccountActor 内处理 LoginType+LoginName 鉴权、选英雄创角与跨节点顶号
		&account.AccountService{},    //账号 AccountActor 对外唯一服务入口

		////////// 3. 本节点全部 ActorHandler 注册器（4）//////////
		&actorhandler.SessionActorHandler{}, //向 ActorManager 绑定 SessionActor 邮箱消息处理器
		&actorhandler.AccountActorHandler{}, //向 ActorManager 绑定 AccountActor 邮箱消息处理器
		&actorhandler.PlayerActorHandler{},  //向 ActorManager 绑定 PlayerActor 邮箱消息处理器
		&actorhandler.MapActorHandler{},     //向 ActorManager 绑定 MapActor 邮箱消息处理器

		////////// 4. 对外 gRPC 服务（1）//////////
		&gamerpc.GameRpcImpl{}, //同构 Game 节点对外 gRPC 接口实现（顶号、推包、时钟、活跃地图监控）
	)

	// 集中全量绑定全部 21 个奇数客户端请求协议（启动期 PostInject 强制校验零遗漏）
	network.BindHandlers(container, dispatcher, map[clientpb.MsgId]any{
		// 1. 登录、创角与基础心跳（101 - 199）
		clientpb.MsgId_HEART_REQ:        &sessionhandler.MsgHeartHandler{},
		clientpb.MsgId_PLAYER_LOGIN_REQ: &accounthandler.MsgPlayerLoginHandler{},
		clientpb.MsgId_CREATE_ROLE_REQ:  &accounthandler.MsgCreateRoleHandler{},

		// 2. 英雄、属性点与天赋系统（201 - 299）
		clientpb.MsgId_GET_HERO_PROFILE_REQ: &playerhandler.MsgGetHeroProfileHandler{},
		clientpb.MsgId_SWITCH_HERO_REQ:      &playerhandler.MsgSwitchHeroHandler{},
		clientpb.MsgId_ALLOCATE_ATTR_REQ:    &playerhandler.MsgAllocateAttrHandler{},
		clientpb.MsgId_LEARN_TALENT_REQ:     &playerhandler.MsgLearnTalentHandler{},
		clientpb.MsgId_RESET_TALENT_REQ:     &playerhandler.MsgResetTalentHandler{},

		// 3. 地图场景、本服/跨服传送与私人演武房（301 - 399）
		clientpb.MsgId_MAP_ENTER_REQ:           &mapscenehandler.MsgMapEnterHandler{},
		clientpb.MsgId_MAP_CHANGE_MAP_REQ:      &mapscenehandler.MsgMapChangeMapHandler{},
		clientpb.MsgId_MAP_CREATE_PRIVATE_REQ:  &mapscenehandler.MsgMapCreatePrivateHandler{},
		clientpb.MsgId_MAP_JOIN_PRIVATE_REQ:    &mapscenehandler.MsgMapJoinPrivateHandler{},
		clientpb.MsgId_MAP_LIST_REQ:            &mapscenehandler.MsgMapListHandler{},
		clientpb.MsgId_MAP_MOVE_REQ:            &mapscenehandler.MsgMapMoveHandler{},
		clientpb.MsgId_MAP_RESPAWN_REQ:         &mapscenehandler.MsgMapRespawnHandler{},
		clientpb.MsgId_MAP_SPAWN_UNIT_REQ:      &mapscenehandler.MsgMapSpawnUnitHandler{},
		clientpb.MsgId_MAP_TOGGLE_PVP_CAMP_REQ: &mapscenehandler.MsgMapTogglePvpCampHandler{},

		// 4. GAS 技能战斗与实时调试（401 - 499）
		clientpb.MsgId_MAP_CAST_ABILITY_REQ:   &mapscenehandler.MsgMapCastAbilityHandler{},
		clientpb.MsgId_MAP_CANCEL_ABILITY_REQ: &mapscenehandler.MsgMapCancelAbilityHandler{},
		clientpb.MsgId_MAP_GAS_DEBUG_SUB_REQ:  &mapscenehandler.MsgMapGasDebugSubHandler{},

		// 5. 地图聊天频道（501 - 599）
		clientpb.MsgId_MAP_CHAT_REQ: &mapscenehandler.MsgMapChatHandler{},
	})
}
