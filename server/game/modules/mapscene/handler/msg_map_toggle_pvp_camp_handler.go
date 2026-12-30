package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
切换 PVP 阵营协议处理器
*/
type MsgMapTogglePvpCampHandler struct {
	playerService *player.PlayerService `inject:""` //切换自由混战/红队/蓝队阵营
}

/*
功能: Handle 处理切换阵营请求
*/
func (h *MsgMapTogglePvpCampHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapTogglePvpCampReq) {
	h.playerService.HandleMapTogglePvpCamp(pa, req)
}
