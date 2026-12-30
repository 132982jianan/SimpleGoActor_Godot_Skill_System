package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
进入地图场景协议处理器
*/
type MsgMapEnterHandler struct {
	playerService *player.PlayerService `inject:""` //加载玩家至绑定 MapActor 并下发场景实体全量快照
}

/*
功能: Handle 处理进入地图请求
*/
func (h *MsgMapEnterHandler) Handle(pa *playeractor.PlayerActor, _ *clientpb.MapEnterReq) {
	h.playerService.HandleMapEnter(pa)
}
