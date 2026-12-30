package player

import (
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player/manager"
	"simplegoactor/server/insight/modules/player/model"
)

/*
Insight MMO 玩家管理与在线成长调参领域对外唯一服务入口
*/
type PlayerAdminService struct {
	playerAdminManager *manager.PlayerAdminManager `inject:""` //执行玩家检索与在线成长/英雄/传送调参
}

func (s *PlayerAdminService) HandleSearchPlayers(adminContext *httputil.AdminContext) (any, error) {
	keyword := adminContext.Request.URL.Query().Get("keyword")
	if keyword == "" {
		keyword = adminContext.Request.URL.Query().Get("playerId")
	}
	if keyword == "" {
		keyword = adminContext.Request.URL.Query().Get("account")
	}
	return s.playerAdminManager.HandleSearchPlayers(keyword)
}

func (s *PlayerAdminService) HandleModifyGrowth(
	adminContext *httputil.AdminContext,
	req *model.PlayerModifyGrowthRequest,
) (any, error) {
	return s.playerAdminManager.HandleModifyGrowth(adminContext.Principal, adminContext.RemoteIP, req)
}
