package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
订阅 GAS 深度调试面板快照协议处理器
*/
type MsgMapGasDebugSubHandler struct {
	playerService *player.PlayerService `inject:""` //订阅指定实体的属性 Modifier、Tag 引用计数与 BT 节点实时透视
}

/*
功能: Handle 处理 GAS 调试订阅请求
*/
func (h *MsgMapGasDebugSubHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapGasDebugSubReq) {
	h.playerService.HandleMapGasDebugSub(pa, req)
}
