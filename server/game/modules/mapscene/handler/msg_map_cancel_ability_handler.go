package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
取消当前施放技能协议处理器
*/
type MsgMapCancelAbilityHandler struct {
	playerService *player.PlayerService `inject:""` //主动打断当前正在运行的技能行为树
}

/*
功能: Handle 处理取消技能请求
*/
func (h *MsgMapCancelAbilityHandler) Handle(pa *playeractor.PlayerActor, _ *clientpb.MapCancelAbilityReq) {
	h.playerService.HandleMapCancelAbility(pa)
}
