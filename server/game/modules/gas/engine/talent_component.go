package engine

import (
	"fmt"
	"strconv"

	"simplegoactor/server/game/modules/gas/attribute"
)

/*
单实体 GAS 天赋修饰器组件（完整复刻老李 TalentSystem 4 类修饰器：属性/技能倍率&减CD/投射物追加弹头/替换技能）
*/
type TalentComponent struct {
	engine          *GasEngine      //所属 GAS 引擎
	owner           *CombatUnit     //宿主战斗实体
	learnedIDs      []int32         //已生效天赋 ID 列表
	damageBonusPct  map[int32]int32 //abilityId -> 额外伤害千分比加成
	cdReducePct     map[int32]int32 //abilityId -> 额外冷却缩减千分比
	extraProjEffs   map[int32][]int32 //abilityId -> 投射物命中追加 EffectID 列表（如爆裂火球追加火海）
	extraProjStatus map[int32][]ExtraPayloadStatus //abilityId -> 投射物命中追加 Status 列表
	replacedMap     map[int32]int32 //oldAbilityId -> newAbilityId
}

/*
天赋向投射物追加的弹头状态条目
*/
type ExtraPayloadStatus struct {
	StatusID int32 //追加状态 ID
	Stacks   int32 //追加层数
}

/*
功能: NewTalentComponent 创建实体天赋修饰器组件
*/
func NewTalentComponent(engine *GasEngine, owner *CombatUnit) *TalentComponent {
	return &TalentComponent{
		engine:          engine,
		owner:           owner,
		damageBonusPct:  make(map[int32]int32),
		cdReducePct:     make(map[int32]int32),
		extraProjEffs:   make(map[int32][]int32),
		extraProjStatus: make(map[int32][]ExtraPayloadStatus),
		replacedMap:     make(map[int32]int32),
	}
}

/*
功能: ApplyTalents 幂等重建并应用指定天赋列表（先全量回滚旧天赋再按 Excel TalentConfig 逐条挂载）
*/
func (tc *TalentComponent) ApplyTalents(talentIDs []int32) {
	// 1. 回滚全部旧天赋产生的属性修饰器与技能替换
	tc.ClearAll()

	tables := tc.engine.Tables()
	for _, tid := range talentIDs {
		cfg := tables.TbTalentConfig.Get(tid)
		if cfg == nil || cfg.HeroId != tc.owner.HeroID {
			continue
		}
		tc.learnedIDs = append(tc.learnedIDs, tid)

		switch cfg.ModifierType {
		case "ATTRIBUTE":
			// params: attrId|op(ADD/MUL)|value
			if len(cfg.Params) >= 3 {
				val, _ := strconv.ParseFloat(cfg.Params[2], 64)
				tc.owner.Attrs.AddModifier(attribute.AttributeModifier{
					AttrID:   cfg.Params[0],
					Op:       attribute.ModifierOp(cfg.Params[1]),
					Value:    val,
					SourceID: fmt.Sprintf("talent:%d", tid),
					Label:    "天赋:" + cfg.Name,
				})
			}

		case "EFFECT":
			// params: DAMAGE_MULT|350 或 CD_REDUCE_PCT|250
			if len(cfg.Params) >= 2 {
				val, _ := strconv.Atoi(cfg.Params[1])
				switch cfg.Params[0] {
				case "DAMAGE_MULT":
					tc.damageBonusPct[cfg.TargetId] += int32(val)
				case "CD_REDUCE_PCT":
					tc.cdReducePct[cfg.TargetId] += int32(val)
				}
			}

		case "PROJECTILE_PAYLOAD":
			// params: EFFECT|2014 或 STATUS|301|1
			if len(cfg.Params) >= 2 {
				switch cfg.Params[0] {
				case "EFFECT":
					effID, _ := strconv.Atoi(cfg.Params[1])
					if effID > 0 {
						tc.extraProjEffs[cfg.TargetId] = append(tc.extraProjEffs[cfg.TargetId], int32(effID))
					}
				case "STATUS":
					stID, _ := strconv.Atoi(cfg.Params[1])
					stacks := 1
					if len(cfg.Params) >= 3 {
						if s, err := strconv.Atoi(cfg.Params[2]); err == nil && s > 0 {
							stacks = s
						}
					}
					if stID > 0 {
						tc.extraProjStatus[cfg.TargetId] = append(tc.extraProjStatus[cfg.TargetId], ExtraPayloadStatus{
							StatusID: int32(stID),
							Stacks:   int32(stacks),
						})
					}
				}
			}

		case "REPLACE_ABILITY":
			// params: newAbilityId
			if len(cfg.Params) >= 1 {
				newID, _ := strconv.Atoi(cfg.Params[0])
				if newID > 0 && cfg.TargetId > 0 {
					if newCfg := tables.TbAbilityConfig.Get(int32(newID)); newCfg != nil {
						tc.owner.Abilities.ReplaceAbility(cfg.TargetId, newCfg)
						tc.replacedMap[cfg.TargetId] = int32(newID)
					}
				}
			}
		}
	}
}

/*
功能: ClearAll 撤销当前全部天赋修饰器并恢复被替换的原始技能
*/
func (tc *TalentComponent) ClearAll() {
	for _, tid := range tc.learnedIDs {
		tc.owner.Attrs.RemoveModifiersBySource(fmt.Sprintf("talent:%d", tid))
	}
	tables := tc.engine.Tables()
	for oldID, newID := range tc.replacedMap {
		if oldCfg := tables.TbAbilityConfig.Get(oldID); oldCfg != nil {
			tc.owner.Abilities.ReplaceAbility(newID, oldCfg)
		}
	}
	tc.learnedIDs = nil
	tc.damageBonusPct = make(map[int32]int32)
	tc.cdReducePct = make(map[int32]int32)
	tc.extraProjEffs = make(map[int32][]int32)
	tc.extraProjStatus = make(map[int32][]ExtraPayloadStatus)
	tc.replacedMap = make(map[int32]int32)
}

/*
功能: DamageBonusPct 返回天赋对指定技能的额外伤害千分比加成
*/
func (tc *TalentComponent) DamageBonusPct(abilityID int32) int32 {
	return tc.damageBonusPct[abilityID]
}

/*
功能: CdReducePct 返回天赋对指定技能的额外冷却缩减千分比
*/
func (tc *TalentComponent) CdReducePct(abilityID int32) int32 {
	return tc.cdReducePct[abilityID]
}

/*
功能: ExtraProjectileEffects 返回天赋给指定技能投射物追加的命中效果列表
*/
func (tc *TalentComponent) ExtraProjectileEffects(abilityID int32) []int32 {
	return tc.extraProjEffs[abilityID]
}

/*
功能: ExtraProjectileStatuses 返回天赋给指定技能投射物追加的弹头状态列表
*/
func (tc *TalentComponent) ExtraProjectileStatuses(abilityID int32) []ExtraPayloadStatus {
	return tc.extraProjStatus[abilityID]
}
