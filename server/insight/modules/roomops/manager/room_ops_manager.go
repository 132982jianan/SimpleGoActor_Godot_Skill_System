package manager

import (
	"fmt"
	"sort"
	"strings"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/roomops/model"
)

/*
Insight MMO 活跃地图 MapActor 监控、运维控制与全集群逻辑时钟管理器
*/
type RoomOpsManager struct {
	authService *auth.AuthService `inject:""` //记录地图控制与时钟调整审计日志
}

/*
功能: HandleListActiveMaps 汇聚全集群全部同构 Game/Cross 节点的活跃 MapActor 列表
*/
func (m *RoomOpsManager) HandleListActiveMaps(filterKey string) (map[string]any, error) {
	if !rpc.HasDefaultCluster() {
		return nil, httputil.ServiceUnavailable("cluster rpc unavailable")
	}
	trimmed := strings.TrimSpace(filterKey)
	items := make([]map[string]any, 0, 16)
	for _, node := range rpc.ListHealthyNodes(etcd.NodeKindGame) {
		ans, err := rpc.CallGame(node.RoutingID(), rpcpb.GameRpcServiceClient.GmListActiveMaps, &rpcpb.GameGmListActiveMapsAsk{})
		if err != nil || ans == nil {
			continue
		}
		for _, mp := range ans.GetMaps() {
			if trimmed != "" && !strings.Contains(mp.GetMapKey(), trimmed) && !strings.Contains(mp.GetMapName(), trimmed) {
				continue
			}
			items = append(items, map[string]any{
				"mapKey":          mp.GetMapKey(),
				"mapId":           mp.GetMapId(),
				"mapName":         mp.GetMapName(),
				"gameNodeId":      mp.GetGameNodeId(),
				"serverMode":      node.ServerMode,
				"isPrivate":       mp.GetIsPrivate(),
				"allowPvp":        mp.GetAllowPvp(),
				"playerCount":     mp.GetPlayerCount(),
				"aiHeroCount":     mp.GetAiHeroCount(),
				"monsterCount":    mp.GetMonsterCount(),
				"projectileCount": mp.GetProjectileCount(),
				"magicFieldCount": mp.GetMagicFieldCount(),
				"createdAt":       mp.GetCreatedAt(),
			})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return fmt.Sprint(items[i]["mapKey"]) < fmt.Sprint(items[j]["mapKey"])
	})
	return map[string]any{
		"total": len(items),
		"items": items,
	}, nil
}

/*
功能: HandleGetMapDetail 查询指定 Game/Cross 节点上单个 MapActor 的全量实体列表与 GAS Tag/Status 摘要
*/
func (m *RoomOpsManager) HandleGetMapDetail(gameNodeID int32, mapKey string) (map[string]any, error) {
	key := strings.TrimSpace(mapKey)
	if key == "" || gameNodeID <= 0 {
		return nil, httputil.BadRequest("gameNodeId 与 mapKey 不能为空")
	}
	ans, err := rpc.CallGame(gameNodeID, rpcpb.GameRpcServiceClient.GmGetMapDetail, &rpcpb.GameGmGetMapDetailAsk{
		MapKey: key,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return nil, httputil.NotFound("未找到目标活跃地图 MapActor")
	}
	entities := make([]map[string]any, 0, len(ans.GetEntities()))
	for _, ent := range ans.GetEntities() {
		entities = append(entities, map[string]any{
			"entityId":   ent.GetEntityId(),
			"entityType": ent.GetEntityType(),
			"playerId":   ent.GetPlayerId(),
			"name":       ent.GetName(),
			"heroId":     ent.GetHeroId(),
			"level":      ent.GetLevel(),
			"hp":         ent.GetHp(),
			"hpMax":      ent.GetHpMax(),
			"mp":         ent.GetMp(),
			"shield":     ent.GetShield(),
			"x":          ent.GetX(),
			"y":          ent.GetY(),
			"alive":      ent.GetAlive(),
			"tags":       ent.GetTags(),
			"statuses":   ent.GetStatuses(),
		})
	}
	sum := ans.GetSummary()
	return map[string]any{
		"summary": map[string]any{
			"mapKey":          sum.GetMapKey(),
			"mapId":           sum.GetMapId(),
			"mapName":         sum.GetMapName(),
			"gameNodeId":      sum.GetGameNodeId(),
			"isPrivate":       sum.GetIsPrivate(),
			"allowPvp":        sum.GetAllowPvp(),
			"playerCount":     sum.GetPlayerCount(),
			"aiHeroCount":     sum.GetAiHeroCount(),
			"monsterCount":    sum.GetMonsterCount(),
			"projectileCount": sum.GetProjectileCount(),
			"magicFieldCount": sum.GetMagicFieldCount(),
		},
		"entities": entities,
	}, nil
}

/*
功能: HandleControlMap 运维控制指定活跃 MapActor（关闭私人房 / 清空 AI 英雄 / 重置野怪）并记录审计日志
*/
func (m *RoomOpsManager) HandleControlMap(
	principal *httputil.AdminPrincipal,
	remoteIP string,
	req *model.ControlMapRequest,
) (map[string]any, error) {
	if req == nil || req.GameNodeID <= 0 || strings.TrimSpace(req.MapKey) == "" {
		return nil, httputil.BadRequest("gameNodeId 与 mapKey 不能为空")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "管理员运维操作"
	}
	ans, err := rpc.CallGame(req.GameNodeID, rpcpb.GameRpcServiceClient.GmControlMap, &rpcpb.GameGmControlMapAsk{
		MapKey:   strings.TrimSpace(req.MapKey),
		Action:   strings.TrimSpace(req.Action),
		Operator: principal.Username,
		Reason:   reason,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		msg := "操作地图失败"
		if ans != nil && ans.GetMessage() != "" {
			msg = ans.GetMessage()
		}
		return nil, httputil.BadRequest(msg)
	}
	m.authService.RecordAuditLog(
		principal.Username, "map", "map."+req.Action,
		fmt.Sprintf("node:%d/map:%s", req.GameNodeID, req.MapKey),
		fmt.Sprintf("action=%s reason=%s", req.Action, reason),
		true, "ok", remoteIP,
	)
	return map[string]any{
		"mapKey":  req.MapKey,
		"message": ans.GetMessage(),
	}, nil
}

/*
功能: HandleGetClock 查询全集群当前逻辑时钟状态
*/
func (m *RoomOpsManager) HandleGetClock() (map[string]any, error) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{})
	if err != nil || ans == nil {
		return map[string]any{
			"offsetMs":     clock.OffsetMillis(),
			"serverTimeMs": clock.NowMillis(),
		}, nil
	}
	clock.SetOffsetMillis(ans.GetOffsetMs())
	return map[string]any{
		"physicalTimeMs": ans.GetServerTimeMs() - ans.GetOffsetMs(),
		"offsetMs":       ans.GetOffsetMs(),
		"serverTimeMs":   ans.GetServerTimeMs(),
	}, nil
}

/*
功能: HandleAdvanceClock 管理员快进或重置全集群逻辑时钟
*/
func (m *RoomOpsManager) HandleAdvanceClock(
	principal *httputil.AdminPrincipal,
	remoteIP string,
	req *model.ClockAdvanceRequest,
) (map[string]any, error) {
	ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.SyncClockAdvance, &rpcpb.CenterSyncClockAdvanceAsk{
		DeltaMs:   req.DeltaSeconds * 1000,
		ResetZero: req.ResetZero,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return nil, httputil.ServiceUnavailable("调整中心服逻辑时钟失败")
	}
	clock.SetOffsetMillis(ans.GetOffsetMs())
	m.authService.RecordAuditLog(
		principal.Username, "clock", "clock.advance", "global_clock",
		fmt.Sprintf("deltaSec=%d resetZero=%v newOffsetMs=%d", req.DeltaSeconds, req.ResetZero, ans.GetOffsetMs()),
		true, "ok", remoteIP,
	)
	return map[string]any{
		"physicalTimeMs": ans.GetServerTimeMs() - ans.GetOffsetMs(),
		"offsetMs":       ans.GetOffsetMs(),
		"serverTimeMs":   ans.GetServerTimeMs(),
	}, nil
}
