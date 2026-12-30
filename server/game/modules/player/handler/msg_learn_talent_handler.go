package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
学习天赋修饰器协议处理器
*/
type MsgLearnTalentHandler struct {
	playerService *player.PlayerService `inject:""` //扣除天赋点并向角色 GAS 引擎实时注入天赋修饰器
}

/*
功能: Handle 处理学习天赋请求
*/
func (h *MsgLearnTalentHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.LearnTalentReq) {
	h.playerService.HandleLearnTalent(pa, req)
}
