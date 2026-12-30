package tag

import "sort"

/*
单实体引用计数层级标签容器（运行于 MapActor 单 goroutine 内，零互斥锁）
*/
type TagContainer struct {
	registry      *TagRegistry    //全局只读层级标签注册表
	tag2CountMap  map[string]int32 //直接持有的标签 ID -> 引用计数
	dirty         bool            //是否发生增删变更（供 MapActor 增量推送客户端）
}

/*
功能: NewTagContainer 为战斗实体创建层级标签容器
*/
func NewTagContainer(registry *TagRegistry) *TagContainer {
	return &TagContainer{
		registry:     registry,
		tag2CountMap: make(map[string]int32, 8),
	}
}

/*
功能: AddTag 添加标签（引用计数 +1），并自动强制清除全部互斥标签（含继承自互斥父标签的子标签）
*/
func (container *TagContainer) AddTag(tagID string) {
	if tagID == "" {
		return
	}
	// 1. 移除与新标签互斥的已有标签（如获得 state.invulnerable 自动清除所有 status.debuff 与控制标签）
	if container.registry != nil {
		for _, exclID := range container.registry.Exclusions(tagID) {
			container.ForceRemoveMatching(exclID)
		}
	}

	// 2. 递增引用计数
	prev := container.tag2CountMap[tagID]
	container.tag2CountMap[tagID] = prev + 1
	if prev == 0 {
		container.dirty = true
	}
}

/*
功能: RemoveTag 移除标签（引用计数 -1，归零后真正移除）
*/
func (container *TagContainer) RemoveTag(tagID string) {
	if tagID == "" {
		return
	}
	count, exists := container.tag2CountMap[tagID]
	if !exists {
		return
	}
	if count <= 1 {
		delete(container.tag2CountMap, tagID)
		container.dirty = true
		return
	}
	container.tag2CountMap[tagID] = count - 1
}

/*
功能: ForceRemoveMatching 强制清除自身等于或继承自 targetTagID 的全部直接标签（忽略引用计数）
*/
func (container *TagContainer) ForceRemoveMatching(targetTagID string) []string {
	if targetTagID == "" {
		return nil
	}
	removed := make([]string, 0, 4)
	for existingID := range container.tag2CountMap {
		if existingID == targetTagID || (container.registry != nil && container.registry.InheritsFrom(existingID, targetTagID)) {
			removed = append(removed, existingID)
		}
	}
	for _, id := range removed {
		delete(container.tag2CountMap, id)
		container.dirty = true
	}
	return removed
}

/*
功能: HasTag 检查实体是否持有指定标签（includeInherited=true 时支持父子继承匹配）
*/
func (container *TagContainer) HasTag(tagID string, includeInherited bool) bool {
	if tagID == "" {
		return false
	}
	if container.tag2CountMap[tagID] > 0 {
		return true
	}
	if !includeInherited || container.registry == nil {
		return false
	}
	for existingID := range container.tag2CountMap {
		if container.registry.InheritsFrom(existingID, tagID) {
			return true
		}
	}
	return false
}

/*
功能: HasAnyTag 判断是否持有列表中任意一个标签（支持继承）
*/
func (container *TagContainer) HasAnyTag(tags []string) bool {
	for _, t := range tags {
		if container.HasTag(t, true) {
			return true
		}
	}
	return false
}

/*
功能: HasAllTags 判断是否同时持有列表中的全部标签（支持继承）
*/
func (container *TagContainer) HasAllTags(tags []string) bool {
	for _, t := range tags {
		if !container.HasTag(t, true) {
			return false
		}
	}
	return true
}

/*
功能: DirectTags 返回排序后的当前全部直接标签 ID 列表
*/
func (container *TagContainer) DirectTags() []string {
	if len(container.tag2CountMap) == 0 {
		return nil
	}
	out := make([]string, 0, len(container.tag2CountMap))
	for id := range container.tag2CountMap {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

/*
功能: RefCount 返回指定直接标签的引用计数
*/
func (container *TagContainer) RefCount(tagID string) int32 {
	return container.tag2CountMap[tagID]
}

/*
功能: ClearAll 清空全部直接标签
*/
func (container *TagContainer) ClearAll() {
	if len(container.tag2CountMap) > 0 {
		container.tag2CountMap = make(map[string]int32, 8)
		container.dirty = true
	}
}

/*
功能: ConsumeDirty 读取并复位标签脏标记
*/
func (container *TagContainer) ConsumeDirty() bool {
	if !container.dirty {
		return false
	}
	container.dirty = false
	return true
}

/*
功能: Registry 返回关联的只读标签注册表
*/
func (container *TagContainer) Registry() *TagRegistry {
	return container.registry
}
