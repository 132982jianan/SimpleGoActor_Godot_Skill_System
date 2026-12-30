package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
释放 GAS 技能协议处理器
*/
type MsgMapCastAbilityHandler struct {
	playerService *player.PlayerService `inject:""` //将客户端瞄准参数转发至 MapActor 触发 GAS 行为树执行
}

/*
功能: Handle 处理释放 GAS 技能请求
*/
func (h *MsgMapCastAbilityHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.MapCastAbilityReq) {
	h.playerService.HandleMapCastAbility(pa, req)
}
