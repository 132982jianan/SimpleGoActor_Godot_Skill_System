package mmo

/*
玩家已分配的一级基础属性点明细（内嵌于 DbPlayer）
*/
type AllocatedAttrs struct {
	Strength     int32 //已分配力量点（提升物攻与最大生命）
	Intelligence int32 //已分配智力点（提升法攻、治疗与最大法力）
	Agility      int32 //已分配敏捷点（提升暴击率与移速）
	Vitality     int32 //已分配耐力点（提升最大生命与防御）
}
