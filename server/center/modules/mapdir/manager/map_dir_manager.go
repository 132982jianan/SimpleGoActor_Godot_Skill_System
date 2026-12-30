package manager

import (
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"

	"simplegoactor/server/center/modules/mapdir/actor"
	"simplegoactor/server/center/modules/mapdir/model"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
全局私人演武房目录管理器，在唯一 MapDirectoryActor 内无锁串行分配 6 位房号并维护路由表
*/
type MapDirectoryManager struct {
}

/*
功能: ensureInit 懒初始化目录状态表
*/
func (mapDirectoryManager *MapDirectoryManager) ensureInit(dirActor *actor.MapDirectoryActor) {
	if dirActor.State.Code2EntryMap == nil {
		dirActor.State.Code2EntryMap = make(map[string]*model.PrivateMapEntry)
	}
}

/*
功能: HandleAllocPrivateMap 分配全局唯一 6 位私人演武房房号并登记承载 Game 节点
*/
func (mapDirectoryManager *MapDirectoryManager) HandleAllocPrivateMap(
	dirActor *actor.MapDirectoryActor,
	ask *rpcpb.CenterAllocPrivateMapAsk,
) (*rpcpb.CenterAllocPrivateMapAnswer, error) {
	mapDirectoryManager.ensureInit(dirActor)

	// 1. 生成不重复的 6 位数字房号（100000 ~ 999999）
	roomCode := ""
	for attempt := 0; attempt < 64; attempt++ {
		candidate := fmt.Sprintf("%06d", 100000+rand.IntN(900000))
		if _, exists := dirActor.State.Code2EntryMap[candidate]; !exists {
			roomCode = candidate
			break
		}
	}
	if roomCode == "" {
		return &rpcpb.CenterAllocPrivateMapAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SERVICE_UNAVAILABLE),
		}, nil
	}

	// 2. 登记活跃私人房路由条目
	title := strings.TrimSpace(ask.GetTitle())
	if title == "" {
		title = fmt.Sprintf("演武试炼房 #%s", roomCode)
	}
	mapID := ask.GetMapId()
	if mapID <= 0 {
		mapID = 1004
	}
	dirActor.State.Code2EntryMap[roomCode] = &model.PrivateMapEntry{
		RoomCode:   roomCode,
		GameNodeID: ask.GetGameNodeId(),
		MapID:      mapID,
		Title:      title,
		CreatorID:  ask.GetCreatorId(),
		CreatedAt:  clock.NowMillis(),
	}

	return &rpcpb.CenterAllocPrivateMapAnswer{
		Ok:         true,
		RoomCode:   roomCode,
		GameNodeId: ask.GetGameNodeId(),
	}, nil
}

/*
功能: HandleQueryPrivateMap 查询 6 位私人房所在同构 Game 节点路由
*/
func (mapDirectoryManager *MapDirectoryManager) HandleQueryPrivateMap(
	dirActor *actor.MapDirectoryActor,
	ask *rpcpb.CenterQueryPrivateMapAsk,
) (*rpcpb.CenterQueryPrivateMapAnswer, error) {
	mapDirectoryManager.ensureInit(dirActor)
	entry, exists := dirActor.State.Code2EntryMap[strings.TrimSpace(ask.GetRoomCode())]
	if !exists || entry == nil {
		return &rpcpb.CenterQueryPrivateMapAnswer{Found: false}, nil
	}
	return &rpcpb.CenterQueryPrivateMapAnswer{
		Found:      true,
		RoomCode:   entry.RoomCode,
		GameNodeId: entry.GameNodeID,
		MapId:      entry.MapID,
		Title:      entry.Title,
	}, nil
}

/*
功能: HandleReleasePrivateMap 释放已销毁私人房的 6 位房号路由
*/
func (mapDirectoryManager *MapDirectoryManager) HandleReleasePrivateMap(
	dirActor *actor.MapDirectoryActor,
	ask *rpcpb.CenterReleasePrivateMapAsk,
) (*rpcpb.CenterReleasePrivateMapAnswer, error) {
	mapDirectoryManager.ensureInit(dirActor)
	code := strings.TrimSpace(ask.GetRoomCode())
	if existing, exists := dirActor.State.Code2EntryMap[code]; exists && existing != nil {
		if ask.GetGameNodeId() <= 0 || existing.GameNodeID == ask.GetGameNodeId() {
			delete(dirActor.State.Code2EntryMap, code)
		}
	}
	return &rpcpb.CenterReleasePrivateMapAnswer{Ok: true}, nil
}

/*
功能: HandleListPrivateMaps 分页返回全服活跃私人演武房列表
*/
func (mapDirectoryManager *MapDirectoryManager) HandleListPrivateMaps(
	dirActor *actor.MapDirectoryActor,
	ask *rpcpb.CenterListPrivateMapsAsk,
) (*rpcpb.CenterListPrivateMapsAnswer, error) {
	mapDirectoryManager.ensureInit(dirActor)
	filterCode := strings.TrimSpace(ask.GetRoomCode())
	list := make([]*model.PrivateMapEntry, 0, len(dirActor.State.Code2EntryMap))
	for _, entry := range dirActor.State.Code2EntryMap {
		if filterCode != "" && entry.RoomCode != filterCode {
			continue
		}
		list = append(list, entry)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})

	total := int32(len(list))
	page := int(ask.GetPage())
	pageSize := int(ask.GetPageSize())
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	start := (page - 1) * pageSize
	if start >= len(list) {
		return &rpcpb.CenterListPrivateMapsAnswer{Total: total}, nil
	}
	end := start + pageSize
	if end > len(list) {
		end = len(list)
	}

	items := make([]*rpcpb.ActivePrivateMapItem, 0, end-start)
	for _, entry := range list[start:end] {
		items = append(items, &rpcpb.ActivePrivateMapItem{
			RoomCode:   entry.RoomCode,
			GameNodeId: entry.GameNodeID,
			MapId:      entry.MapID,
			Title:      entry.Title,
			CreatorId:  entry.CreatorID,
			CreatedAt:  entry.CreatedAt,
		})
	}
	return &rpcpb.CenterListPrivateMapsAnswer{Total: total, Items: items}, nil
}

/*
功能: HandleShutdown 优雅停服关闭 MapDirectoryActor
*/
func (mapDirectoryManager *MapDirectoryManager) HandleShutdown(
	dirActor *actor.MapDirectoryActor,
) (*rpcpb.CenterActorShutdownAnswer, error) {
	dirActor.Close()
	return &rpcpb.CenterActorShutdownAnswer{Ok: true}, nil
}
