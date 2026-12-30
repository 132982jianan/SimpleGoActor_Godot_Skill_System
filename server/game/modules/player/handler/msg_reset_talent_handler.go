package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
重置当前英雄全部天赋协议处理器
*/
type MsgResetTalentHandler struct {
	playerService *player.PlayerService `inject:""` //返还当前英雄已消耗天赋点并回滚全部天赋修饰器
}

/*
功能: Handle 处理重置天赋请求
*/
func (h *MsgResetTalentHandler) Handle(pa *playeractor.PlayerActor, _ *clientpb.ResetTalentReq) {
	h.playerService.HandleResetTalent(pa)
}
