package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
查询公共地图与活跃私人演武房列表协议处理器
*/
type MsgMapListHandler struct {
	playerService *player.PlayerService `inject:""` //聚合本服与跨服全部公共地图及私人演武房实时人数
}

/*
功能: Handle 处理地图列表查询请求
*/
func (h *MsgMapListHandler) Handle(pa *playeractor.PlayerActor, _ *clientpb.MapListReq) {
	h.playerService.HandleMapList(pa)
}
