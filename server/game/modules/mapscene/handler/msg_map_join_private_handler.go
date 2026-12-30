package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
加入私人演武试炼房协议处理器
*/
type MsgMapJoinPrivateHandler struct {
	playerService *player.PlayerService `inject:""` //按 6 位房号寻址并进入好友私人演武房（支持跨节点自动切服）
}

/*
功能: Handle 处理加入私人演武房请求
*/
func (h *MsgMapJoinPrivateHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapJoinPrivateReq) {
	h.playerService.HandleMapJoinPrivate(pa, req)
}
