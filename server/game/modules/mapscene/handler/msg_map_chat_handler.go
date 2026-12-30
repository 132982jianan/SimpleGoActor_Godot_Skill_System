package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
地图频道自由聊天协议处理器
*/
type MsgMapChatHandler struct {
	playerService *player.PlayerService `inject:""` //校验并将聊天内容广播至当前 MapActor 全员
}

/*
功能: Handle 处理地图聊天请求
*/
func (h *MsgMapChatHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapChatReq) {
	h.playerService.HandleMapChat(pa, req)
}
