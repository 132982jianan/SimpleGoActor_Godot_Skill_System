package tag

import "simplegoactor/server/common/xls"

/*
层级标签静态注册表（从 Luban TagConfig 预构建父子继承链与互斥只读缓存）
*/
type TagRegistry struct {
	id2CfgMap          map[string]*xls.TagConfig //标签 ID -> Luban 配置
	id2ParentsMap      map[string][]string       //标签 ID -> 从近到远的全部父标签链（不含自身）
	id2ExclusionsMap   map[string][]string       //标签 ID -> 含继承在内的全部互斥标签列表
}

/*
功能: NewTagRegistry 根据 Luban TagConfig 列表构建只读层级标签关系缓存
*/
func NewTagRegistry(configs []*xls.TagConfig) *TagRegistry {
	registry := &TagRegistry{
		id2CfgMap:        make(map[string]*xls.TagConfig, len(configs)),
		id2ParentsMap:    make(map[string][]string, len(configs)),
		id2ExclusionsMap: make(map[string][]string, len(configs)),
	}
	for _, cfg := range configs {
		if cfg == nil || cfg.Id == "" {
			continue
		}
		registry.id2CfgMap[cfg.Id] = cfg
	}

	// 1. 预计算每个标签的完整父继承链（如 status.burn -> [status.debuff, status]）
	for tagID := range registry.id2CfgMap {
		parents := make([]string, 0, 4)
		visited := map[string]bool{tagID: true}
		curr := registry.id2CfgMap[tagID].ParentTagId
		for curr != "" && !visited[curr] {
			parentCfg, exists := registry.id2CfgMap[curr]
			if !exists {
				break
			}
			visited[curr] = true
			parents = append(parents, curr)
			curr = parentCfg.ParentTagId
		}
		registry.id2ParentsMap[tagID] = parents
	}

	// 2. 预计算每个标签（含其父标签）的全部互斥标签集合
	for tagID, cfg := range registry.id2CfgMap {
		exclSet := make(map[string]struct{})
		for _, ex := range cfg.MutuallyExclusiveTags {
			if ex != "" {
				exclSet[ex] = struct{}{}
			}
		}
		for _, parentID := range registry.id2ParentsMap[tagID] {
			if parentCfg := registry.id2CfgMap[parentID]; parentCfg != nil {
				for _, ex := range parentCfg.MutuallyExclusiveTags {
					if ex != "" {
						exclSet[ex] = struct{}{}
					}
				}
			}
		}
		exclusions := make([]string, 0, len(exclSet))
		for ex := range exclSet {
			exclusions = append(exclusions, ex)
		}
		registry.id2ExclusionsMap[tagID] = exclusions
	}
	return registry
}

/*
功能: InheritsFrom 判断 tagID 是否等于或继承自 ancestorID
*/
func (registry *TagRegistry) InheritsFrom(tagID string, ancestorID string) bool {
	if tagID == ancestorID {
		return true
	}
	for _, parentID := range registry.id2ParentsMap[tagID] {
		if parentID == ancestorID {
			return true
		}
	}
	return false
}

/*
功能: Parents 返回指定标签的父继承链只读副本
*/
func (registry *TagRegistry) Parents(tagID string) []string {
	src := registry.id2ParentsMap[tagID]
	if len(src) == 0 {
		return nil
	}
	out := make([]string, len(src))
	copy(out, src)
	return out
}

/*
功能: Exclusions 返回指定标签的互斥标签列表
*/
func (registry *TagRegistry) Exclusions(tagID string) []string {
	return registry.id2ExclusionsMap[tagID]
}

/*
功能: DisplayName 返回标签中文显示名
*/
func (registry *TagRegistry) DisplayName(tagID string) string {
	if cfg := registry.id2CfgMap[tagID]; cfg != nil && cfg.DisplayName != "" {
		return cfg.DisplayName
	}
	return tagID
}
