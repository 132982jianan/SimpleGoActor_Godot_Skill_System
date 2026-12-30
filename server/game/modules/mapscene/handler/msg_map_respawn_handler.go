package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
玩家阵亡复活协议处理器
*/
type MsgMapRespawnHandler struct {
	playerService *player.PlayerService `inject:""` //处理本图出生点复活或回城满血复活
}

/*
功能: Handle 处理复活请求
*/
func (h *MsgMapRespawnHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapRespawnReq) {
	h.playerService.HandleMapRespawn(pa, req)
}
