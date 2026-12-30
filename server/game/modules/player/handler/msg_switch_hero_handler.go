package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
切换英雄职业协议处理器
*/
type MsgSwitchHeroHandler struct {
	playerService *player.PlayerService `inject:""` //执行 6 大英雄自由切换并实时同步至所在 MapActor
}

/*
功能: Handle 处理切换英雄请求
*/
func (h *MsgSwitchHeroHandler) Handle(pa *playeractor.PlayerActor, req *clientpb.SwitchHeroReq) {
	h.playerService.HandleSwitchHero(pa, req)
}
