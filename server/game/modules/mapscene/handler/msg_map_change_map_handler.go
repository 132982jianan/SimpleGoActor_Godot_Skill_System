package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
地图传送与本服<->跨服直连切服协议处理器
*/
type MsgMapChangeMapHandler struct {
	playerService *player.PlayerService `inject:""` //执行同节点切图或本服<->跨服同构节点带数据无缝传送
}

/*
功能: Handle 处理地图传送请求
*/
func (h *MsgMapChangeMapHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapChangeMapReq) {
	h.playerService.HandleMapChangeMap(pa, req)
}
