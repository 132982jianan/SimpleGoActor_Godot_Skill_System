package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player"
)

/*
Insight MMO 玩家管理与成长调参 HTTP 控制器
*/
type PlayerAdminController struct {
	authService        *auth.AuthService          `inject:""` //校验后台 JWT 与角色权限
	playerAdminService *player.PlayerAdminService `inject:""` //处理玩家检索与等级/属性点/天赋点/英雄/传送调参
}

func (c *PlayerAdminController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("GET /api/admin/players", httputil.HandleAuthGet(c.authService, c.playerAdminService.HandleSearchPlayers))
	serveMux.HandleFunc("POST /api/admin/players/growth", httputil.HandleWriteJSON(c.authService, c.playerAdminService.HandleModifyGrowth))
}
