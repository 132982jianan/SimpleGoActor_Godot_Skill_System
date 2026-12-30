package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/roomops"
)

/*
Insight MMO 活跃地图监控、运维控制与时钟 HTTP 控制器
*/
type RoomOpsController struct {
	authService    *auth.AuthService       `inject:""` //校验后台 JWT 与角色权限
	roomOpsService *roomops.RoomOpsService `inject:""` //调度活跃地图监控、运维控制与逻辑时钟接口
}

func (c *RoomOpsController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("GET /api/admin/maps", httputil.HandleAuthGet(c.authService, c.roomOpsService.HandleListActiveMaps))
	serveMux.HandleFunc("GET /api/admin/maps/detail", httputil.HandleAuthGet(c.authService, c.roomOpsService.HandleGetMapDetail))
	serveMux.HandleFunc("POST /api/admin/maps/control", httputil.HandleWriteJSON(c.authService, c.roomOpsService.HandleControlMap))
	serveMux.HandleFunc("GET /api/admin/clock", httputil.HandleAuthGet(c.authService, c.roomOpsService.HandleGetClock))
	serveMux.HandleFunc("POST /api/admin/clock/advance", httputil.HandleWriteJSON(c.authService, c.roomOpsService.HandleAdvanceClock))
}
