package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
竞技场/私人房召唤与清理 AI 英雄陪练及野怪协议处理器
*/
type MsgMapSpawnUnitHandler struct {
	playerService *player.PlayerService `inject:""` //转发召唤 AI 英雄/野怪或清理指令至当前 MapActor
}

/*
功能: Handle 处理召唤/清理单位请求
*/
func (h *MsgMapSpawnUnitHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapSpawnUnitReq) {
	h.playerService.HandleMapSpawnUnit(pa, req)
}
