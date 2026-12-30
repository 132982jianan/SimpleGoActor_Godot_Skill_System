package engine

import (
	"math"

	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/attribute"
	"simplegoactor/server/game/modules/gas/tag"
)

/*
挂接完整 GAS 组件栈的 MMO 统一战斗实体（玩家英雄、AI 英雄陪练与野怪首领共用同一结构体）
*/
type CombatUnit struct {
	EntityID       int32                  //场景内唯一实体 ID
	EntityType     clientpb.MapEntityType //PLAYER / AI_HERO / MONSTER
	PlayerID       int64                  //真人玩家 ID（非玩家为 0）
	SessionID      int64                  //在线玩家会话 ID（用于异步推帧）
	HeroID         int32                  //英雄 ID（1..6，野怪为 0）
	MonsterID      int32                  //野怪 ID（非野怪为 0）
	IsBoss         bool                   //是否精英首领
	Name           string                 //显示名称
	Camp           int32                  //阵营（0自由混战 1红队 2蓝队 99野怪）
	X              float32                //世界坐标 X
	Y              float32                //世界坐标 Y
	Facing         float32                //朝向弧度
	Radius         float32                //碰撞半径（默认 22px）
	Alive          bool                   //是否存活
	RespawnReadyMs int64                  //阵亡后复活就绪时间戳

	// 一级属性加点（仅玩家有效）
	AllocStrength     int32 //已分配力量点
	AllocIntelligence int32 //已分配智力点
	AllocAgility      int32 //已分配敏捷点
	AllocVitality     int32 //已分配耐力点

	// 嘲讽状态（由 Taunt Effect 设置）
	TauntTargetID int32 //被强制嘲讽锁定的目标实体 ID
	TauntUntilMs  int64 //嘲讽结束时间戳

	// 核心 GAS 5 大组件（全部在 MapActor 单 goroutine 内无锁运行）
	Tags      *tag.TagContainer             //层级标签容器（引用计数+继承+互斥）
	Attrs     *attribute.AttributeContainer //属性集+ScalableValue+Modifier+Vital生命/法力/护盾
	Statuses  *StatusComponent              //Buff/Debuff 生命周期与事件监听容器
	Abilities *AbilityComponent             //技能实例、行为树与 Feature 容器
	Talents   *TalentComponent              //天赋修饰器容器

	// AI / 移动脏状态
	Moving       bool    //当前是否在移动
	MoveDirX     float32 //期望移动方向 X
	MoveDirY     float32 //期望移动方向 Y
	MoveDirty    bool    //位置是否发生变化
	HomeX        float32 //野怪出生点 X
	HomeY        float32 //野怪出生点 Y
	ExpReward    int64   //击杀经验奖励
	AggroRange   float32 //野怪仇恨半径
	AttackRange  float32 //野怪攻击射程
}

/*
功能: NewHeroCombatUnit 构建玩家或 AI 英雄战斗实体并按 Excel 配置初始化全部 GAS 组件
*/
func NewHeroCombatUnit(
	engine *GasEngine,
	entityID int32,
	entityType clientpb.MapEntityType,
	playerID int64,
	sessionID int64,
	name string,
	heroID int32,
	level int32,
	camp int32,
	x, y float32,
	allocStr, allocInt, allocAgi, allocVit int32,
	learnedTalents []int32,
) *CombatUnit {
	tables := engine.Tables()
	heroCfg := tables.TbHeroConfig.Get(heroID)
	if heroCfg == nil {
		heroCfg = tables.TbHeroConfig.Get(1)
		heroID = 1
	}
	scalePct := int32(1000)
	if lvCfg := tables.TbHeroLevelConfig.Get(level); lvCfg != nil {
		scalePct = lvCfg.StatScalePct
	}

	unit := &CombatUnit{
		EntityID:          entityID,
		EntityType:        entityType,
		PlayerID:          playerID,
		SessionID:         sessionID,
		HeroID:            heroID,
		Name:              name,
		Camp:              camp,
		X:                 x,
		Y:                 y,
		Radius:            22,
		Alive:             true,
		AllocStrength:     allocStr,
		AllocIntelligence: allocInt,
		AllocAgility:      allocAgi,
		AllocVitality:     allocVit,
		Tags:              tag.NewTagContainer(engine.TagRegistry()),
		Attrs:             attribute.NewHeroAttributeContainer(heroCfg, level, scalePct, allocStr, allocInt, allocAgi, allocVit),
	}
	unit.Statuses = NewStatusComponent(engine, unit)
	unit.Abilities = NewAbilityComponent(engine, unit)
	unit.Talents = NewTalentComponent(engine, unit)

	// 1. 学习英雄全部 6 个 Excel 技能（含被动技能自动挂载 PassiveStatusFeature）
	for _, abID := range heroCfg.AbilityIds {
		if abCfg := tables.TbAbilityConfig.Get(abID); abCfg != nil {
			unit.Abilities.LearnAbility(abCfg)
		}
	}

	// 2. 应用已解锁天赋修饰器（属性/技能增伤/投射物追加弹头/替换技能）
	unit.Talents.ApplyTalents(learnedTalents)
	unit.Attrs.SetHP(unit.Attrs.Get(attribute.AttrMaxHealth))
	unit.Attrs.SetMP(unit.Attrs.Get(attribute.AttrMaxMana))
	return unit
}

/*
功能: NewMonsterCombatUnit 构建野外怪物或精英首领战斗实体（100% 复用 GAS 组件栈）
*/
func NewMonsterCombatUnit(
	engine *GasEngine,
	entityID int32,
	monCfg *xls.MonsterConfig,
	x, y float32,
) *CombatUnit {
	tables := engine.Tables()
	radius := float32(22)
	if monCfg.IsBoss {
		radius = 32
	}
	unit := &CombatUnit{
		EntityID:    entityID,
		EntityType:  clientpb.MapEntityType_ENTITY_TYPE_MONSTER,
		MonsterID:   monCfg.Id,
		IsBoss:      monCfg.IsBoss,
		Name:        monCfg.Name,
		Camp:        99,
		X:           x,
		Y:           y,
		HomeX:       x,
		HomeY:       y,
		Radius:      radius,
		Alive:       true,
		ExpReward:   monCfg.ExpReward,
		AggroRange:  float32(monCfg.AggroRange),
		AttackRange: float32(monCfg.AttackRange),
		Tags:        tag.NewTagContainer(engine.TagRegistry()),
		Attrs:       attribute.NewMonsterAttributeContainer(monCfg),
	}
	unit.Statuses = NewStatusComponent(engine, unit)
	unit.Abilities = NewAbilityComponent(engine, unit)
	unit.Talents = NewTalentComponent(engine, unit)

	for _, abID := range monCfg.AbilityIds {
		if abCfg := tables.TbAbilityConfig.Get(abID); abCfg != nil {
			unit.Abilities.LearnAbility(abCfg)
		}
	}
	return unit
}

/*
功能: DistanceTo 计算与另一实体的欧氏距离
*/
func (u *CombatUnit) DistanceTo(other *CombatUnit) float32 {
	dx := float64(u.X - other.X)
	dy := float64(u.Y - other.Y)
	return float32(math.Hypot(dx, dy))
}

/*
功能: DistanceToPoint 计算到指定世界坐标点的欧氏距离
*/
func (u *CombatUnit) DistanceToPoint(px, py float32) float32 {
	dx := float64(u.X - px)
	dy := float64(u.Y - py)
	return float32(math.Hypot(dx, dy))
}

/*
功能: BuildEntityInfo 构建下发给客户端的场景实体完整快照
*/
func (u *CombatUnit) BuildEntityInfo(nowMs int64) *clientpb.MapEntityInfo {
	shield, shieldMax := u.Attrs.ShieldTotals()
	return &clientpb.MapEntityInfo{
		EntityId:       u.EntityID,
		EntityType:     u.EntityType,
		PlayerId:       u.PlayerID,
		HeroId:         u.HeroID,
		MonsterId:      u.MonsterID,
		Name:           u.Name,
		Level:          u.Attrs.Level(),
		Camp:           u.Camp,
		X:              u.X,
		Y:              u.Y,
		Facing:         u.Facing,
		Hp:             int32(math.Round(u.Attrs.HP())),
		HpMax:          int32(math.Round(u.Attrs.Get(attribute.AttrMaxHealth))),
		Mp:             int32(math.Round(u.Attrs.MP())),
		MpMax:          int32(math.Round(u.Attrs.Get(attribute.AttrMaxMana))),
		Shield:         shield,
		ShieldMax:      shieldMax,
		MoveSpeed:      int32(math.Round(u.Attrs.Get(attribute.AttrMoveSpeed))),
		Alive:          u.Alive,
		RespawnReadyMs: u.RespawnReadyMs,
		Tags:           u.Tags.DirectTags(),
		Statuses:       u.Statuses.BuildStatusSnapshots(nowMs),
		IsBoss:         u.IsBoss,
	}
}

/*
功能: BuildStatDelta 构建下发给客户端的实体数值增量结构
*/
func (u *CombatUnit) BuildStatDelta() *clientpb.EntityStatDelta {
	shield, shieldMax := u.Attrs.ShieldTotals()
	return &clientpb.EntityStatDelta{
		EntityId:       u.EntityID,
		HeroId:         u.HeroID,
		Level:          u.Attrs.Level(),
		Camp:           u.Camp,
		Hp:             int32(math.Round(u.Attrs.HP())),
		HpMax:          int32(math.Round(u.Attrs.Get(attribute.AttrMaxHealth))),
		Mp:             int32(math.Round(u.Attrs.MP())),
		MpMax:          int32(math.Round(u.Attrs.Get(attribute.AttrMaxMana))),
		Shield:         shield,
		ShieldMax:      shieldMax,
		MoveSpeed:      int32(math.Round(u.Attrs.Get(attribute.AttrMoveSpeed))),
		Alive:          u.Alive,
		RespawnReadyMs: u.RespawnReadyMs,
	}
}

/*
功能: BuildGasDebugSnapshot 构建定向推送给调试面板的 GAS 内部全量透视快照
*/
func (u *CombatUnit) BuildGasDebugSnapshot(engine *GasEngine, nowMs int64) *clientpb.GasDebugSnapshot {
	attrEntries := u.Attrs.DebugSnapshot()
	pbAttrs := make([]*clientpb.GasAttrDebug, 0, len(attrEntries))
	for _, ae := range attrEntries {
		pbAttrs = append(pbAttrs, &clientpb.GasAttrDebug{
			AttrId:     ae.AttrID,
			BaseValue:  ae.BaseValue,
			FinalValue: ae.FinalValue,
			Modifiers:  ae.Modifiers,
		})
	}

	directTags := u.Tags.DirectTags()
	pbTags := make([]*clientpb.GasTagDebug, 0, len(directTags))
	reg := u.Tags.Registry()
	for _, tid := range directTags {
		pbTags = append(pbTags, &clientpb.GasTagDebug{
			TagId:       tid,
			DisplayName: reg.DisplayName(tid),
			RefCount:    u.Tags.RefCount(tid),
			Parents:     reg.Parents(tid),
		})
	}

	activeAbName, activeBtNode := u.Abilities.ActiveCastingDebug()
	return &clientpb.GasDebugSnapshot{
		EntityId:          u.EntityID,
		EntityName:        u.Name,
		HeroId:            u.HeroID,
		Level:             u.Attrs.Level(),
		Attrs:             pbAttrs,
		Tags:              pbTags,
		Statuses:          u.Statuses.BuildStatusSnapshots(nowMs),
		ActiveAbilityName: activeAbName,
		ActiveBtNode:      activeBtNode,
		RecentEvents:      engine.EventBus().RecentEvents(u.EntityID),
	}
}
