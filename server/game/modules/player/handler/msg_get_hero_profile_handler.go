package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
拉取角色英雄属性与天赋详情协议处理器
*/
type MsgGetHeroProfileHandler struct {
	playerService *player.PlayerService `inject:""` //获取当前角色完整英雄属性、加点与已学天赋
}

/*
功能: Handle 处理拉取角色英雄详情请求
*/
func (h *MsgGetHeroProfileHandler) Handle(pa *playeractor.PlayerActor, _ *clientpb.GetHeroProfileReq) {
	h.playerService.HandleGetHeroProfile(pa)
}
