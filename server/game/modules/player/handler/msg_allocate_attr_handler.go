package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
分配一级属性点协议处理器
*/
type MsgAllocateAttrHandler struct {
	playerService *player.PlayerService `inject:""` //分配力量/智力/敏捷/耐力点并联动二级属性重算
}

/*
功能: Handle 处理属性加点请求
*/
func (h *MsgAllocateAttrHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.AllocateAttrReq) {
	h.playerService.HandleAllocateAttr(pa, req)
}
