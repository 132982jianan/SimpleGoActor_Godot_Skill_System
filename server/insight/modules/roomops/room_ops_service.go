package roomops

import (
	"strconv"

	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/roomops/manager"
	"simplegoactor/server/insight/modules/roomops/model"
)

/*
Insight MMO 活跃地图监控、运维控制与逻辑时钟领域对外唯一服务入口
*/
type RoomOpsService struct {
	roomOpsManager *manager.RoomOpsManager `inject:""` //执行全集群 MapActor 查询、控制与时钟调整
}

func (s *RoomOpsService) HandleListActiveMaps(adminContext *httputil.AdminContext) (any, error) {
	return s.roomOpsManager.HandleListActiveMaps(adminContext.Request.URL.Query().Get("keyword"))
}

func (s *RoomOpsService) HandleGetMapDetail(adminContext *httputil.AdminContext) (any, error) {
	q := adminContext.Request.URL.Query()
	nodeID, _ := strconv.Atoi(q.Get("gameNodeId"))
	return s.roomOpsManager.HandleGetMapDetail(int32(nodeID), q.Get("mapKey"))
}

func (s *RoomOpsService) HandleControlMap(adminContext *httputil.AdminContext, req *model.ControlMapRequest) (any, error) {
	return s.roomOpsManager.HandleControlMap(adminContext.Principal, adminContext.RemoteIP, req)
}

func (s *RoomOpsService) HandleGetClock(_ *httputil.AdminContext) (any, error) {
	return s.roomOpsManager.HandleGetClock()
}

func (s *RoomOpsService) HandleAdvanceClock(adminContext *httputil.AdminContext, req *model.ClockAdvanceRequest) (any, error) {
	return s.roomOpsManager.HandleAdvanceClock(adminContext.Principal, adminContext.RemoteIP, req)
}
