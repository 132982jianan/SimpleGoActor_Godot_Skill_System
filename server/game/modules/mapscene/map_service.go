package mapscene

import (
	"strings"
	"sync"

	commonactor "simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/rpcpb"
	mapactor "simplegoactor/server/game/modules/mapscene/actor"
	"simplegoactor/server/game/modules/mapscene/manager"
)

/*
MMO 地图场景对外唯一服务入口（托管同构 Game 节点内全部常驻公共图与私人演武房 MapActor）
*/
type MapService struct {
	appConfig    *config.AppConfig        `inject:""` //读取当前节点运行模式（normal / cross）
	actorManager *commonactor.ActorManager `inject:""` //停服广播与活跃地图数统计
	mapManager   *manager.MapManager      `inject:""` //在 MapActor 邮箱内处理全部地图与 GAS 战斗逻辑

	mu         sync.RWMutex        //仅保护活跃 mapKey 索引集合（只用于运维列举，绝不涉及业务战斗状态）
	activeKeys map[string]struct{} //当前节点已创建的 MapActor 键集合
}

/*
功能: Name 返回服务名称
*/
func (s *MapService) Name() string {
	return "MapService"
}

/*
功能: Order 返回业务服务启动优先级
*/
func (s *MapService) Order() int {
	return di.OrderBusiness
}

/*
功能: Init 初始化活跃地图索引
*/
func (s *MapService) Init() error {
	s.activeKeys = make(map[string]struct{}, 16)
	return nil
}

/*
功能: Start 启动本同构节点归属的常驻公共地图 MapActor（normal 启动 1001/1003；cross 启动 1002）
*/
func (s *MapService) Start() error {
	isCrossNode := strings.EqualFold(s.appConfig.Node.ServerMode, "cross")
	for _, mapCfg := range config.Tables().TbMapConfig.GetDataList() {
		if mapCfg.MapType != "PUBLIC" {
			continue
		}
		if mapCfg.IsCross != isCrossNode {
			continue
		}
		mapKey := manager.PublicMapKey(mapCfg.Id)
		s.trackKey(mapKey)
		// 投递一次初始化查询以预热常驻公共图（自动刷新野怪与竞技场 AI）
		_, _ = s.CallMapMonitorDetail(mapKey, false)
	}
	return nil
}

/*
功能: Stop 停服时优雅关闭全部活跃 MapActor
*/
func (s *MapService) Stop() error {
	for _, key := range s.ListTrackedKeys() {
		_, _ = commonactor.CallProto[*rpcpb.MapShutdownAnswer](mapactor.MapActorID{MapKey: key}, &rpcpb.MapShutdownAsk{})
	}
	return nil
}

func (s *MapService) trackKey(mapKey string) {
	s.mu.Lock()
	if s.activeKeys == nil {
		s.activeKeys = make(map[string]struct{}, 16)
	}
	s.activeKeys[mapKey] = struct{}{}
	s.mu.Unlock()
}

func (s *MapService) untrackKey(mapKey string) {
	s.mu.Lock()
	delete(s.activeKeys, mapKey)
	s.mu.Unlock()
}

/*
功能: ListTrackedKeys 返回当前节点已跟踪的全部活跃 MapActor 键列表
*/
func (s *MapService) ListTrackedKeys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.activeKeys))
	for k := range s.activeKeys {
		out = append(out, k)
	}
	return out
}

/*
功能: ActiveMapCount 返回当前活跃 MapActor 数量
*/
func (s *MapService) ActiveMapCount() int32 {
	return int32(commonactor.ActiveCountWith[mapactor.MapActorID](s.actorManager))
}

/*
功能: PublicMapKey 返回公共地图标准 MapKey
*/
func (s *MapService) PublicMapKey(mapID int32) string {
	return manager.PublicMapKey(mapID)
}

// ==================== 供 PlayerActor / GameRpcImpl 调用的强类型入口 ====================

func (s *MapService) CallPlayerEnter(mapKey string, ask *rpcpb.MapPlayerEnterAsk) (*rpcpb.MapPlayerEnterAnswer, error) {
	s.trackKey(mapKey)
	return commonactor.CallProto[*rpcpb.MapPlayerEnterAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallPlayerLeave(mapKey string, ask *rpcpb.MapPlayerLeaveAsk) (*rpcpb.MapPlayerLeaveAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapPlayerLeaveAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallPlayerMove(mapKey string, ask *rpcpb.MapPlayerMoveAsk) (*rpcpb.MapPlayerMoveAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapPlayerMoveAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallCastAbility(mapKey string, ask *rpcpb.MapCastAbilityAsk) (*rpcpb.MapCastAbilityAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapCastAbilityAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallCancelAbility(mapKey string, ask *rpcpb.MapCancelAbilityAsk) (*rpcpb.MapCancelAbilityAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapCancelAbilityAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallPlayerRespawn(mapKey string, ask *rpcpb.MapPlayerRespawnAsk) (*rpcpb.MapPlayerRespawnAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapPlayerRespawnAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallSyncGrowth(mapKey string, ask *rpcpb.MapPlayerSyncGrowthAsk) (*rpcpb.MapPlayerSyncGrowthAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapPlayerSyncGrowthAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallSpawnUnit(mapKey string, ask *rpcpb.MapSpawnUnitAsk) (*rpcpb.MapSpawnUnitAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapSpawnUnitAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallTogglePvpCamp(mapKey string, ask *rpcpb.MapTogglePvpCampAsk) (*rpcpb.MapTogglePvpCampAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapTogglePvpCampAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallGasDebugSub(mapKey string, ask *rpcpb.MapGasDebugSubAsk) (*rpcpb.MapGasDebugSubAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapGasDebugSubAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallMapChat(mapKey string, ask *rpcpb.MapChatAsk) (*rpcpb.MapChatAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapChatAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
}

func (s *MapService) CallMapMonitorDetail(mapKey string, includeEntities bool) (*rpcpb.MapGetMonitorDetailAnswer, error) {
	return commonactor.CallProto[*rpcpb.MapGetMonitorDetailAnswer](mapactor.MapActorID{MapKey: mapKey}, &rpcpb.MapGetMonitorDetailAsk{
		IncludeEntities: includeEntities,
	})
}

func (s *MapService) CallMapAdminControl(mapKey string, ask *rpcpb.MapAdminControlAsk) (*rpcpb.MapAdminControlAnswer, error) {
	ans, err := commonactor.CallProto[*rpcpb.MapAdminControlAnswer](mapactor.MapActorID{MapKey: mapKey}, ask)
	if err == nil && ans != nil && ans.GetOk() && ask.GetAction() == "close_private" {
		s.untrackKey(mapKey)
	}
	return ans, err
}

/*
功能: ListActiveMapSummaries 遍历本节点全部活跃 MapActor 采集摘要（供客户端与 Insight 后台展示）
*/
func (s *MapService) ListActiveMapSummaries() []*rpcpb.GmActiveMapItem {
	keys := s.ListTrackedKeys()
	out := make([]*rpcpb.GmActiveMapItem, 0, len(keys))
	for _, key := range keys {
		ans, err := s.CallMapMonitorDetail(key, false)
		if err != nil || ans == nil || !ans.GetOk() || ans.GetSummary() == nil {
			s.untrackKey(key)
			continue
		}
		out = append(out, ans.GetSummary())
	}
	return out
}

// ==================== 供 MapActorHandler 绑定的内部回调转发 ====================

func (s *MapService) HandlePlayerEnter(ma *mapactor.MapActor, ask *rpcpb.MapPlayerEnterAsk) (*rpcpb.MapPlayerEnterAnswer, error) {
	return s.mapManager.HandleMapPlayerEnter(ma, ask)
}

func (s *MapService) HandlePlayerLeave(ma *mapactor.MapActor, ask *rpcpb.MapPlayerLeaveAsk) (*rpcpb.MapPlayerLeaveAnswer, error) {
	ans, err := s.mapManager.HandleMapPlayerLeave(ma, ask)
	if ma.State.IsPrivate && ma.State.Engine != nil && ma.State.Engine.PlayerCount() == 0 {
		s.untrackKey(ma.ID.MapKey)
	}
	return ans, err
}

func (s *MapService) HandlePlayerMove(ma *mapactor.MapActor, ask *rpcpb.MapPlayerMoveAsk) (*rpcpb.MapPlayerMoveAnswer, error) {
	return s.mapManager.HandleMapPlayerMove(ma, ask)
}

func (s *MapService) HandleCastAbility(ma *mapactor.MapActor, ask *rpcpb.MapCastAbilityAsk) (*rpcpb.MapCastAbilityAnswer, error) {
	return s.mapManager.HandleMapCastAbility(ma, ask)
}

func (s *MapService) HandleCancelAbility(ma *mapactor.MapActor, ask *rpcpb.MapCancelAbilityAsk) (*rpcpb.MapCancelAbilityAnswer, error) {
	return s.mapManager.HandleMapCancelAbility(ma, ask)
}

func (s *MapService) HandlePlayerRespawn(ma *mapactor.MapActor, ask *rpcpb.MapPlayerRespawnAsk) (*rpcpb.MapPlayerRespawnAnswer, error) {
	return s.mapManager.HandleMapPlayerRespawn(ma, ask)
}

func (s *MapService) HandleSyncGrowth(ma *mapactor.MapActor, ask *rpcpb.MapPlayerSyncGrowthAsk) (*rpcpb.MapPlayerSyncGrowthAnswer, error) {
	return s.mapManager.HandleMapPlayerSyncGrowth(ma, ask)
}

func (s *MapService) HandleSpawnUnit(ma *mapactor.MapActor, ask *rpcpb.MapSpawnUnitAsk) (*rpcpb.MapSpawnUnitAnswer, error) {
	return s.mapManager.HandleMapSpawnUnit(ma, ask)
}

func (s *MapService) HandleTogglePvpCamp(ma *mapactor.MapActor, ask *rpcpb.MapTogglePvpCampAsk) (*rpcpb.MapTogglePvpCampAnswer, error) {
	return s.mapManager.HandleMapTogglePvpCamp(ma, ask)
}

func (s *MapService) HandleGasDebugSub(ma *mapactor.MapActor, ask *rpcpb.MapGasDebugSubAsk) (*rpcpb.MapGasDebugSubAnswer, error) {
	return s.mapManager.HandleMapGasDebugSub(ma, ask)
}

func (s *MapService) HandleMapChat(ma *mapactor.MapActor, ask *rpcpb.MapChatAsk) (*rpcpb.MapChatAnswer, error) {
	return s.mapManager.HandleMapChat(ma, ask)
}

func (s *MapService) HandleMapTick(ma *mapactor.MapActor, _ *rpcpb.MapTickAsk) (*rpcpb.MapTickAnswer, error) {
	return s.mapManager.HandleMapTick(ma)
}

func (s *MapService) HandleMapMonitorDetail(ma *mapactor.MapActor, ask *rpcpb.MapGetMonitorDetailAsk) (*rpcpb.MapGetMonitorDetailAnswer, error) {
	// 预热公共地图（Start 时调用 MapMonitorDetail 触发自动初始化）
	if ma.State.Engine == nil && strings.HasPrefix(ma.ID.MapKey, "pub:") {
		parts := strings.Split(ma.ID.MapKey, ":")
		if len(parts) >= 2 {
			var mapID int32
			for _, cfg := range config.Tables().TbMapConfig.GetDataList() {
				if manager.PublicMapKey(cfg.Id) == ma.ID.MapKey {
					mapID = cfg.Id
					break
				}
			}
			if mapID > 0 {
				_ = s.mapManager.BootPublicMap(ma, mapID)
			}
		}
	}
	return s.mapManager.HandleMapGetMonitorDetail(ma, ask)
}

func (s *MapService) HandleMapAdminControl(ma *mapactor.MapActor, ask *rpcpb.MapAdminControlAsk) (*rpcpb.MapAdminControlAnswer, error) {
	return s.mapManager.HandleMapAdminControl(ma, ask)
}

func (s *MapService) HandleMapShutdown(ma *mapactor.MapActor, _ *rpcpb.MapShutdownAsk) (*rpcpb.MapShutdownAnswer, error) {
	return s.mapManager.HandleMapShutdown(ma)
}
