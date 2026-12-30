package attribute

import (
	"fmt"
	"math"
	"sort"

	"simplegoactor/server/common/xls"
)

const (
	AttrStrength     = "strength"      //一级属性：力量
	AttrIntelligence = "intelligence"  //一级属性：智力
	AttrAgility      = "agility"       //一级属性：敏捷
	AttrVitality     = "vitality"      //一级属性：耐力
	AttrPhyAttack    = "phy_attack"    //二级属性：物理攻击力
	AttrMagicAttack  = "magic_attack"  //二级属性：法术攻击力
	AttrDefense      = "defense"       //二级属性：防御力
	AttrCritRate     = "crit_rate"     //二级属性：暴击率千分比（1000=100%）
	AttrMoveSpeed    = "move_speed"    //二级属性：移动速度（px/s）
	AttrMaxHealth    = "max_health"    //二级属性：最大生命值
	AttrMaxMana      = "max_mana"      //二级属性：最大法力值
	AttrManaRegen    = "mana_regen"    //二级属性：每秒回蓝
	AttrCdrPct       = "cdr_pct"       //二级属性：冷却缩减千分比（上限 500=50%）
	AttrHealBonusPct = "heal_bonus_pct"//二级属性：治疗效果加成千分比
)

/*
吸收护盾条目（按到期时间升序优先扣减，护盾击破回调通知所属 Status 移除）
*/
type ShieldEntry struct {
	SourceStatusID int32   //归属 Status 配置 ID
	Remaining      float64 //剩余吸收值
	MaxValue       float64 //初始护盾上限
	ExpireAtMs     int64   //到期时间戳（<=0 表示由所属 Status 控制）
}

/*
单实体 GAS 属性集、ScalableValue 等级缩放、修饰器与 Vital 生命/法力/护盾容器（零互斥锁）
*/
type AttributeContainer struct {
	level           int32                          //当前等级（驱动 ScalableValue 缩放）
	levelScaleRatio float64                        //当前等级成长倍率（来自 HeroLevelConfig.StatScalePct / 1000）
	baseMap         map[string]float64             //静态基础值（英雄初始 + 玩家加点 或 野怪模板）
	finalMap        map[string]float64             //重算缓存的最终值
	modifiers       map[string][]AttributeModifier //attrId -> 修饰器列表
	isMonster       bool                           //是否野怪静态模板（野怪不走英雄一级推导公式）

	hp          float64       //当前生命值
	mp          float64       //当前法力值
	shields     []ShieldEntry //激活的吸收护盾队列
	statDirty   bool          //血/蓝/盾/移速是否发生变化
}

/*
功能: NewHeroAttributeContainer 初始化英雄属性容器（自动按一级属性推导二级属性并满血满蓝）
*/
func NewHeroAttributeContainer(
	heroCfg *xls.HeroConfig,
	level int32,
	levelScalePct int32,
	allocStr, allocInt, allocAgi, allocVit int32,
) *AttributeContainer {
	if level <= 0 {
		level = 1
	}
	scale := float64(levelScalePct) / 1000.0
	if scale <= 0 {
		scale = 1.0
	}
	c := &AttributeContainer{
		level:           level,
		levelScaleRatio: scale,
		baseMap:         make(map[string]float64, 16),
		finalMap:        make(map[string]float64, 16),
		modifiers:       make(map[string][]AttributeModifier, 8),
	}
	c.ApplyHeroBase(heroCfg, level, levelScalePct, allocStr, allocInt, allocAgi, allocVit)
	c.hp = c.Get(AttrMaxHealth)
	c.mp = c.Get(AttrMaxMana)
	c.statDirty = true
	return c
}

/*
功能: NewMonsterAttributeContainer 初始化野怪/首领静态属性容器
*/
func NewMonsterAttributeContainer(monCfg *xls.MonsterConfig) *AttributeContainer {
	c := &AttributeContainer{
		level:           monCfg.Level,
		levelScaleRatio: 1.0,
		baseMap:         make(map[string]float64, 16),
		finalMap:        make(map[string]float64, 16),
		modifiers:       make(map[string][]AttributeModifier, 8),
		isMonster:       true,
	}
	c.baseMap[AttrMaxHealth] = float64(monCfg.MaxHp)
	c.baseMap[AttrMaxMana] = 200
	c.baseMap[AttrPhyAttack] = float64(monCfg.Attack)
	c.baseMap[AttrMagicAttack] = float64(monCfg.Attack)
	c.baseMap[AttrDefense] = float64(monCfg.Defense)
	c.baseMap[AttrMoveSpeed] = float64(monCfg.MoveSpeed)
	c.baseMap[AttrCritRate] = 80
	c.baseMap[AttrManaRegen] = 10
	c.Recalculate()
	c.hp = c.Get(AttrMaxHealth)
	c.mp = c.Get(AttrMaxMana)
	c.statDirty = true
	return c
}

/*
功能: ApplyHeroBase 刷新英雄基础一级属性与等级 ScalableValue 缩放并触发二级属性重算
*/
func (c *AttributeContainer) ApplyHeroBase(
	heroCfg *xls.HeroConfig,
	level int32,
	levelScalePct int32,
	allocStr, allocInt, allocAgi, allocVit int32,
) {
	if level <= 0 {
		level = 1
	}
	scale := float64(levelScalePct) / 1000.0
	if scale <= 0 {
		scale = 1.0
	}
	c.level = level
	c.levelScaleRatio = scale
	c.isMonster = false

	c.baseMap[AttrStrength] = float64(heroCfg.BaseStrength+allocStr) * scale
	c.baseMap[AttrIntelligence] = float64(heroCfg.BaseIntelligence+allocInt) * scale
	c.baseMap[AttrAgility] = float64(heroCfg.BaseAgility+allocAgi) * scale
	c.baseMap[AttrVitality] = float64(heroCfg.BaseVitality+allocVit) * scale
	c.baseMap[AttrMoveSpeed] = float64(heroCfg.BaseMoveSpeed)
	c.baseMap[AttrCdrPct] = 0
	c.baseMap[AttrHealBonusPct] = 0
	c.Recalculate()
}

/*
功能: Recalculate 按一级属性 -> 二级属性依赖顺序全量重算 Final 值并钳制当前 HP/MP
*/
func (c *AttributeContainer) Recalculate() {
	if !c.isMonster {
		// 1. 先结算一级属性（含天赋与 Buff 修饰器）
		strVal := c.evalAttr(AttrStrength, c.baseMap[AttrStrength])
		intVal := c.evalAttr(AttrIntelligence, c.baseMap[AttrIntelligence])
		agiVal := c.evalAttr(AttrAgility, c.baseMap[AttrAgility])
		vitVal := c.evalAttr(AttrVitality, c.baseMap[AttrVitality])
		c.finalMap[AttrStrength] = strVal
		c.finalMap[AttrIntelligence] = intVal
		c.finalMap[AttrAgility] = agiVal
		c.finalMap[AttrVitality] = vitVal

		// 2. 由一级属性推导二级基础属性（对标老李 SecondaryAttributeSet 依赖关系）
		c.baseMap[AttrPhyAttack] = 24 + strVal*2.2 + agiVal*1.1
		c.baseMap[AttrMagicAttack] = 24 + intVal*2.4
		c.baseMap[AttrDefense] = 10 + vitVal*1.3 + strVal*0.4
		c.baseMap[AttrCritRate] = math.Min(750, 100+agiVal*6.0)
		c.baseMap[AttrMaxHealth] = 420 + vitVal*24 + strVal*6
		c.baseMap[AttrMaxMana] = 140 + intVal*8
		c.baseMap[AttrManaRegen] = 2.0 + intVal*0.12
	}

	// 3. 结算全部二级属性最终值
	secondaries := []string{
		AttrPhyAttack, AttrMagicAttack, AttrDefense, AttrCritRate,
		AttrMoveSpeed, AttrMaxHealth, AttrMaxMana, AttrManaRegen,
		AttrCdrPct, AttrHealBonusPct,
	}
	for _, attrID := range secondaries {
		val := c.evalAttr(attrID, c.baseMap[attrID])
		switch attrID {
		case AttrCdrPct:
			val = math.Max(0, math.Min(500, val))
		case AttrMoveSpeed:
			val = math.Max(60, math.Min(650, val))
		case AttrCritRate:
			val = math.Max(0, math.Min(1000, val))
		case AttrMaxHealth, AttrMaxMana:
			val = math.Max(1, val)
		case AttrDefense:
			val = math.Max(0, val)
		}
		c.finalMap[attrID] = val
	}

	// 4. 钳制当前生命与法力不超过最新上限
	if c.hp > c.finalMap[AttrMaxHealth] {
		c.hp = c.finalMap[AttrMaxHealth]
	}
	if c.mp > c.finalMap[AttrMaxMana] {
		c.mp = c.finalMap[AttrMaxMana]
	}
	c.statDirty = true
}

/*
功能: evalAttr 对单个属性应用全部 ADD / MUL / OVERRIDE 修饰器
*/
func (c *AttributeContainer) evalAttr(attrID string, baseVal float64) float64 {
	mods := c.modifiers[attrID]
	if len(mods) == 0 {
		return baseVal
	}
	addSum := 0.0
	mulSum := 0.0
	hasOverride := false
	overrideVal := 0.0
	for _, m := range mods {
		switch m.Op {
		case ModifierOpAdd:
			addSum += m.Value
		case ModifierOpMul:
			mulSum += m.Value
		case ModifierOpOverride:
			hasOverride = true
			overrideVal = m.Value
		}
	}
	if hasOverride {
		return overrideVal
	}
	return (baseVal + addSum) * (1.0 + mulSum/1000.0)
}

/*
功能: AddModifier 添加属性修饰器并触发依赖属性重算
*/
func (c *AttributeContainer) AddModifier(mod AttributeModifier) {
	c.modifiers[mod.AttrID] = append(c.modifiers[mod.AttrID], mod)
	c.Recalculate()
}

/*
功能: RemoveModifiersBySource 按 SourceID 批量移除属性修饰器并重算（确保零残留泄漏）
*/
func (c *AttributeContainer) RemoveModifiersBySource(sourceID string) {
	if sourceID == "" {
		return
	}
	changed := false
	for attrID, list := range c.modifiers {
		kept := list[:0]
		for _, m := range list {
			if m.SourceID == sourceID {
				changed = true
				continue
			}
			kept = append(kept, m)
		}
		if len(kept) == 0 {
			delete(c.modifiers, attrID)
		} else {
			c.modifiers[attrID] = kept
		}
	}
	if changed {
		c.Recalculate()
	}
}

/*
功能: Get 返回指定属性的最终结算值
*/
func (c *AttributeContainer) Get(attrID string) float64 {
	return c.finalMap[attrID]
}

/*
功能: GetBase 返回指定属性的基础值
*/
func (c *AttributeContainer) GetBase(attrID string) float64 {
	return c.baseMap[attrID]
}

/*
功能: Level 返回当前等级
*/
func (c *AttributeContainer) Level() int32 {
	return c.level
}

/*
功能: HP 返回当前生命值
*/
func (c *AttributeContainer) HP() float64 {
	return c.hp
}

/*
功能: MP 返回当前法力值
*/
func (c *AttributeContainer) MP() float64 {
	return c.mp
}

/*
功能: SetHP 直接设置当前生命值（钳制在 [0, MaxHealth]）
*/
func (c *AttributeContainer) SetHP(v float64) {
	maxHP := c.Get(AttrMaxHealth)
	if v < 0 {
		v = 0
	}
	if v > maxHP {
		v = maxHP
	}
	if c.hp != v {
		c.hp = v
		c.statDirty = true
	}
}

/*
功能: ModifyHP 增减生命值并返回实际变化量
*/
func (c *AttributeContainer) ModifyHP(delta float64) float64 {
	before := c.hp
	c.SetHP(c.hp + delta)
	return c.hp - before
}

/*
功能: SetMP 直接设置当前法力值（钳制在 [0, MaxMana]）
*/
func (c *AttributeContainer) SetMP(v float64) {
	maxMP := c.Get(AttrMaxMana)
	if v < 0 {
		v = 0
	}
	if v > maxMP {
		v = maxMP
	}
	if c.mp != v {
		c.mp = v
		c.statDirty = true
	}
}

/*
功能: ModifyMP 增减法力值并返回实际变化量
*/
func (c *AttributeContainer) ModifyMP(delta float64) float64 {
	before := c.mp
	c.SetMP(c.mp + delta)
	return c.mp - before
}

/*
功能: TickRegen 按时间步长自然恢复法力（活着时生效）
*/
func (c *AttributeContainer) TickRegen(dtSec float64) {
	if c.hp <= 0 || dtSec <= 0 {
		return
	}
	regen := c.Get(AttrManaRegen) * dtSec
	if regen > 0 && c.mp < c.Get(AttrMaxMana) {
		c.SetMP(c.mp + regen)
	}
}

/*
功能: AddShield 为实体挂载吸收护盾（同源 Status 覆盖刷新）
*/
func (c *AttributeContainer) AddShield(sourceStatusID int32, amount float64, expireAtMs int64) {
	if amount <= 0 {
		return
	}
	c.RemoveShieldByStatus(sourceStatusID)
	c.shields = append(c.shields, ShieldEntry{
		SourceStatusID: sourceStatusID,
		Remaining:      amount,
		MaxValue:       amount,
		ExpireAtMs:     expireAtMs,
	})
	sort.Slice(c.shields, func(i, j int) bool {
		if c.shields[i].ExpireAtMs <= 0 {
			return false
		}
		if c.shields[j].ExpireAtMs <= 0 {
			return true
		}
		return c.shields[i].ExpireAtMs < c.shields[j].ExpireAtMs
	})
	c.statDirty = true
}

/*
功能: RemoveShieldByStatus 移除指定 Status 挂载的护盾
*/
func (c *AttributeContainer) RemoveShieldByStatus(sourceStatusID int32) {
	kept := c.shields[:0]
	removed := false
	for _, s := range c.shields {
		if s.SourceStatusID == sourceStatusID {
			removed = true
			continue
		}
		kept = append(kept, s)
	}
	c.shields = kept
	if removed {
		c.statDirty = true
	}
}

/*
功能: AbsorbDamage 使用当前护盾队列优先吸收伤害，返回（总吸收量, 被击破的 StatusID 列表）
*/
func (c *AttributeContainer) AbsorbDamage(dmg float64) (float64, []int32) {
	if dmg <= 0 || len(c.shields) == 0 {
		return 0, nil
	}
	totalAbsorbed := 0.0
	var brokenStatusIDs []int32
	kept := c.shields[:0]
	for _, s := range c.shields {
		if dmg <= 0 {
			kept = append(kept, s)
			continue
		}
		if s.Remaining > dmg {
			s.Remaining -= dmg
			totalAbsorbed += dmg
			dmg = 0
			kept = append(kept, s)
		} else {
			totalAbsorbed += s.Remaining
			dmg -= s.Remaining
			brokenStatusIDs = append(brokenStatusIDs, s.SourceStatusID)
		}
	}
	c.shields = kept
	if totalAbsorbed > 0 {
		c.statDirty = true
	}
	return totalAbsorbed, brokenStatusIDs
}

/*
功能: ShieldTotals 返回当前护盾剩余总量与护盾上限总和
*/
func (c *AttributeContainer) ShieldTotals() (int32, int32) {
	rem := 0.0
	mx := 0.0
	for _, s := range c.shields {
		rem += s.Remaining
		mx += s.MaxValue
	}
	return int32(math.Round(rem)), int32(math.Round(mx))
}

/*
功能: ConsumeDirty 读取并复位属性脏标记
*/
func (c *AttributeContainer) ConsumeDirty() bool {
	if !c.statDirty {
		return false
	}
	c.statDirty = false
	return true
}

/*
功能: DebugSnapshot 输出全部属性基础值、最终值与 Modifier 列表供 GAS 调试抽屉展示
*/
func (c *AttributeContainer) DebugSnapshot() []AttrDebugEntry {
	order := []string{
		AttrStrength, AttrIntelligence, AttrAgility, AttrVitality,
		AttrPhyAttack, AttrMagicAttack, AttrDefense, AttrCritRate,
		AttrMoveSpeed, AttrMaxHealth, AttrMaxMana, AttrManaRegen,
		AttrCdrPct, AttrHealBonusPct,
	}
	result := make([]AttrDebugEntry, 0, len(order))
	for _, id := range order {
		mods := c.modifiers[id]
		modDescs := make([]string, 0, len(mods))
		for _, m := range mods {
			if m.Op == ModifierOpMul {
				modDescs = append(modDescs, fmt.Sprintf("%+.1f%% (%s)", m.Value/10.0, m.Label))
			} else {
				modDescs = append(modDescs, fmt.Sprintf("%+.1f (%s)", m.Value, m.Label))
			}
		}
		result = append(result, AttrDebugEntry{
			AttrID:     id,
			BaseValue:  float32(c.baseMap[id]),
			FinalValue: float32(c.finalMap[id]),
			Modifiers:  modDescs,
		})
	}
	return result
}

/*
单条属性调试条目
*/
type AttrDebugEntry struct {
	AttrID     string   //属性键
	BaseValue  float32  //基础值
	FinalValue float32  //最终值
	Modifiers  []string //生效中的修饰器文本列表
}
