package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
玩家地图实时移动协议处理器
*/
type MsgMapMoveHandler struct {
	playerService *player.PlayerService `inject:""` //将移动方向与朝向转发至所在 MapActor 权威步进
}

/*
功能: Handle 处理玩家实时移动请求
*/
func (h *MsgMapMoveHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapMoveReq) {
	h.playerService.HandleMapMove(pa, req)
}
