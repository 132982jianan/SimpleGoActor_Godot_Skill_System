package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
创建私人演武试炼房协议处理器
*/
type MsgMapCreatePrivateHandler struct {
	playerService *player.PlayerService `inject:""` //分配全局唯一 6 位房号并创建独立私人 MapActor
}

/*
功能: Handle 处理创建私人演武房请求
*/
func (h *MsgMapCreatePrivateHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapCreatePrivateReq) {
	h.playerService.HandleMapCreatePrivate(pa, req)
}
