package engine

import (
	"fmt"
	"math"
	"sort"

	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/attribute"
	"simplegoactor/server/game/modules/gas/bt"
	"simplegoactor/server/game/modules/gas/eventbus"
)

/*
施法请求上下文（由客户端或 AI 构造并注入行为树黑板）
*/
type CastContext struct {
	TargetEntityID int32   //可选锁定目标实体 ID
	AimX           float32 //鼠标/瞄准落点 X
	AimY           float32 //鼠标/瞄准落点 Y
	DirX           float32 //施法单位方向 X
	DirY           float32 //施法单位方向 Y
}

/*
单个技能的运行时实例（整合 BehaviorTree + Blackboard + Cooldown/Cost/Toggle/Combo/Passive Features）
*/
type AbilityInstance struct {
	Config             *xls.AbilityConfig //Luban 静态技能配置
	Owner              *CombatUnit        //宿主战斗实体
	Engine             *GasEngine         //GAS 引擎引用
	Blackboard         *bt.Blackboard     //行为树黑板
	BT                 *bt.Instance       //行为树实例
	IsActive           bool               //行为树是否正在运行
	Disabled           bool               //是否被禁用

	// CooldownFeature（支持普通冷却与多充能冷却）
	CdEndMs            int64 //冷却结束时间戳
	CdTotalMs          int32 //本次冷却总时长
	Charges            int32 //当前剩余充能层数
	ChargeRecoverEndMs int64 //下层充能恢复时间戳

	// ComboFeature（连击状态与窗口）
	ComboStage         int32 //当前连击阶段索引（0/1/2）
	ComboExpireMs      int64 //连击窗口结束时间戳

	// ToggleFeature（开关与献祭状态）
	ToggleActive       bool  //当前开关是否处于激活态
}

/*
单实体 GAS 技能组件（对标老李 GameplayAbilityComponent，零互斥锁）
*/
type AbilityComponent struct {
	engine           *GasEngine                 //所属 GAS 引擎
	owner            *CombatUnit                //宿主实体
	id2InstanceMap   map[int32]*AbilityInstance //abilityId -> 实例
	slotOrder        []int32                    //槽位有序技能 ID 列表
	currentCasting   *AbilityInstance           //当前正在运行的主动/连击行为树技能
	dirty            bool                       //技能冷却/充能/连击/开关变化标记
}

/*
功能: NewAbilityComponent 创建实体技能容器组件
*/
func NewAbilityComponent(engine *GasEngine, owner *CombatUnit) *AbilityComponent {
	return &AbilityComponent{
		engine:         engine,
		owner:          owner,
		id2InstanceMap: make(map[int32]*AbilityInstance, 8),
	}
}

/*
功能: LearnAbility 按 Excel AbilityConfig 实例化技能、自动按原型构建行为树并激活被动技能
*/
func (ac *AbilityComponent) LearnAbility(cfg *xls.AbilityConfig) *AbilityInstance {
	if cfg == nil {
		return nil
	}
	if existing, exists := ac.id2InstanceMap[cfg.Id]; exists {
		return existing
	}
	maxCharges := cfg.MaxCharges
	if maxCharges <= 0 {
		maxCharges = 1
	}
	bb := bt.NewBlackboard()
	inst := &AbilityInstance{
		Config:     cfg,
		Owner:      ac.owner,
		Engine:     ac.engine,
		Blackboard: bb,
		Charges:    maxCharges,
	}
	inst.BT = bt.NewInstance(ac.buildExecutionTree(inst), bb)
	ac.id2InstanceMap[cfg.Id] = inst
	ac.rebuildSlotOrder()

	// 被动技能：学习瞬间自动挂载 PassiveStatusFeature 定义的永久状态
	if cfg.Archetype == "PASSIVE" && len(cfg.PassiveStatusIds) > 0 {
		nowMs := ac.engine.World().NowMillis()
		for _, stID := range cfg.PassiveStatusIds {
			ac.owner.Statuses.ApplyStatus(stID, ac.owner, 1, nowMs)
		}
	}
	ac.dirty = true
	return inst
}

/*
功能: ForgetAbility 遗忘技能并卸载其被动/开关状态
*/
func (ac *AbilityComponent) ForgetAbility(abilityID int32) {
	inst, exists := ac.id2InstanceMap[abilityID]
	if !exists {
		return
	}
	nowMs := ac.engine.World().NowMillis()
	if inst.IsActive {
		inst.IsActive = false
		inst.BT.Reset()
	}
	if ac.currentCasting == inst {
		ac.currentCasting = nil
	}
	for _, stID := range inst.Config.PassiveStatusIds {
		ac.owner.Statuses.RemoveStatus(stID, false, nowMs)
	}
	for _, stID := range inst.Config.ToggleStatusIds {
		ac.owner.Statuses.RemoveStatus(stID, false, nowMs)
	}
	delete(ac.id2InstanceMap, abilityID)
	ac.rebuildSlotOrder()
	ac.dirty = true
}

/*
功能: ReplaceAbility 供天赋修饰器在运行时无缝替换指定槽位技能
*/
func (ac *AbilityComponent) ReplaceAbility(oldAbilityID int32, newCfg *xls.AbilityConfig) {
	if newCfg == nil {
		return
	}
	ac.ForgetAbility(oldAbilityID)
	ac.LearnAbility(newCfg)
}

/*
功能: ClearAll 清空全部已学技能（切英雄时调用）
*/
func (ac *AbilityComponent) ClearAll() {
	ids := make([]int32, 0, len(ac.id2InstanceMap))
	for id := range ac.id2InstanceMap {
		ids = append(ids, id)
	}
	for _, id := range ids {
		ac.ForgetAbility(id)
	}
}

/*
功能: TryActivate 尝试激活指定技能（处理连击信号推进、开关反转、Tag 控场校验、冷却/充能/蓝耗校验并启动行为树）
*/
func (ac *AbilityComponent) TryActivate(abilityID int32, castCtx CastContext, nowMs int64) (clientpb.ErrorCode, *AbilityInstance) {
	inst, exists := ac.id2InstanceMap[abilityID]
	if !exists || inst == nil {
		return clientpb.ErrorCode_GAS_ABILITY_NOT_LEARNED, nil
	}
	cfg := inst.Config
	if inst.Disabled || cfg.Archetype == "PASSIVE" {
		return clientpb.ErrorCode_GAS_ABILITY_DISABLED, inst
	}
	if !ac.owner.Alive {
		return clientpb.ErrorCode_GAS_CASTER_DEAD, inst
	}

	// 1. 控场标签校验（支持圣光净化等 allowInStun / allowInSilence 豁免）
	if !cfg.AllowInStun && ac.owner.Tags.HasTag("state.stunned", true) {
		return clientpb.ErrorCode_GAS_CASTER_STUNNED, inst
	}
	if !cfg.AllowInSilence && ac.owner.Tags.HasTag("state.silenced", true) {
		return clientpb.ErrorCode_GAS_CASTER_SILENCED, inst
	}

	// 2. 开关技（TOGGLE / SACRIFICE）重复激活 -> 立即关闭光环/护盾并进入冷却
	if (cfg.Archetype == "TOGGLE" || cfg.Archetype == "SACRIFICE") && inst.ToggleActive {
		ac.deactivateToggle(inst, nowMs)
		return clientpb.ErrorCode_OK, inst
	}

	// 3. 连击技能（COMBO）若行为树正处于连击等待窗口，向黑板发射 event_input_received 推进下一段
	if cfg.Archetype == "COMBO" && inst.IsActive {
		ac.injectCastContext(inst, castCtx)
		inst.Blackboard.Set("event_input_received", true)
		ac.dirty = true
		return clientpb.ErrorCode_OK, inst
	}

	// 4. 冷却与充能校验
	if cfg.MaxCharges > 1 {
		if inst.Charges <= 0 {
			return clientpb.ErrorCode_GAS_ABILITY_IN_COOLDOWN, inst
		}
	} else if inst.CdEndMs > nowMs {
		return clientpb.ErrorCode_GAS_ABILITY_IN_COOLDOWN, inst
	}

	// 5. 蓝量与血量消耗校验
	if cfg.ManaCost > 0 && ac.owner.Attrs.MP() < float64(cfg.ManaCost) {
		return clientpb.ErrorCode_GAS_ABILITY_COST_NOT_ENOUGH, inst
	}
	if cfg.HpCost > 0 && ac.owner.Attrs.HP() <= float64(cfg.HpCost) {
		return clientpb.ErrorCode_GAS_ABILITY_COST_NOT_ENOUGH, inst
	}

	// 6. 写入黑板并启动行为树（对标老李：仅启动状态，冷却/扣蓝由行为树内部 CommitCooldown/CommitCost 节点触发）
	if cfg.Archetype != "TOGGLE" && cfg.Archetype != "SACRIFICE" {
		if ac.currentCasting != nil && ac.currentCasting != inst && ac.currentCasting.IsActive {
			ac.currentCasting.IsActive = false
			ac.currentCasting.BT.Reset()
		}
		ac.currentCasting = inst
	}
	inst.Blackboard.Clear()
	ac.injectCastContext(inst, castCtx)
	inst.BT.Reset()
	inst.IsActive = true
	if cfg.Archetype == "TOGGLE" || cfg.Archetype == "SACRIFICE" {
		inst.ToggleActive = true
	}

	ac.engine.EventBus().Emit(&eventbus.GameEvent{
		Type:      "ability_activated",
		EntityID:  ac.owner.EntityID,
		AbilityID: cfg.Id,
		Detail:    cfg.Name,
	})

	// 立即驱动首帧 Tick（瞬发技能可在当帧直接提交冷却与命中，手感零延迟）
	st := inst.BT.Tick(0)
	if st != bt.StatusRunning {
		ac.finishAbility(inst)
	}
	ac.dirty = true
	return clientpb.ErrorCode_OK, inst
}

/*
功能: CancelActive 强制打断当前正在执行的非开关类技能行为树（被眩晕/沉默/死亡或主动取消时调用）
*/
func (ac *AbilityComponent) CancelActive() {
	if ac.currentCasting != nil && ac.currentCasting.IsActive {
		ac.currentCasting.IsActive = false
		ac.currentCasting.ComboStage = 0
		ac.currentCasting.ComboExpireMs = 0
		ac.currentCasting.BT.Reset()
		ac.currentCasting = nil
		ac.dirty = true
	}
}

/*
功能: Tick 驱动全部充能恢复与活跃行为树执行（由 MapActor 50ms 心跳调用）
*/
func (ac *AbilityComponent) Tick(dtSec float64, nowMs int64) {
	// 1. 充能冷却逐层恢复
	for _, inst := range ac.id2InstanceMap {
		cfg := inst.Config
		if cfg.MaxCharges > 1 && inst.Charges < cfg.MaxCharges && inst.ChargeRecoverEndMs > 0 && nowMs >= inst.ChargeRecoverEndMs {
			inst.Charges++
			if inst.Charges < cfg.MaxCharges {
				recoverMs := ac.effectiveCooldownMs(cfg.Id, int64(cfg.ChargeRecoverMs))
				inst.ChargeRecoverEndMs = nowMs + recoverMs
			} else {
				inst.ChargeRecoverEndMs = 0
			}
			ac.dirty = true
		}

		// 2. 驱动所有处于 IsActive 的行为树（含连击窗口与献祭周期光环）
		if inst.IsActive {
			if !ac.owner.Alive {
				if inst.ToggleActive {
					ac.deactivateToggle(inst, nowMs)
				} else {
					ac.finishAbility(inst)
				}
				continue
			}
			st := inst.BT.Tick(dtSec)
			if st != bt.StatusRunning {
				ac.finishAbility(inst)
			}
		}
	}
}

/*
功能: ReduceCooldown 缩减单个或全部技能冷却时间并补充充能
*/
func (ac *AbilityComponent) ReduceCooldown(targetAbilityID int32, reduceMs int64, reducePct int32, nowMs int64) {
	for id, inst := range ac.id2InstanceMap {
		if targetAbilityID > 0 && id != targetAbilityID {
			continue
		}
		if inst.CdEndMs > nowMs {
			rem := inst.CdEndMs - nowMs
			if reducePct > 0 {
				rem = rem * int64(1000-reducePct) / 1000
			}
			rem -= reduceMs
			if rem <= 0 {
				inst.CdEndMs = 0
			} else {
				inst.CdEndMs = nowMs + rem
			}
			ac.dirty = true
		}
		if inst.Config.MaxCharges > 1 && inst.Charges < inst.Config.MaxCharges && reducePct >= 1000 {
			inst.Charges++
			ac.dirty = true
		}
	}
}

/*
功能: ActiveAbilityIDs 返回当前槽位排序后的技能 ID 列表
*/
func (ac *AbilityComponent) ActiveAbilityIDs() []int32 {
	out := make([]int32, len(ac.slotOrder))
	copy(out, ac.slotOrder)
	return out
}

/*
功能: BuildRuntimeInfos 构建全部技能当前运行态列表供前端渲染冷却/充能/连击/开关动态图标
*/
func (ac *AbilityComponent) BuildRuntimeInfos() []*clientpb.AbilityRuntimeInfo {
	out := make([]*clientpb.AbilityRuntimeInfo, 0, len(ac.slotOrder))
	for _, id := range ac.slotOrder {
		if inst := ac.id2InstanceMap[id]; inst != nil {
			out = append(out, inst.ToProto())
		}
	}
	return out
}

/*
功能: ToProto 导出单个技能实例的运行态 Protobuf 结构
*/
func (inst *AbilityInstance) ToProto() *clientpb.AbilityRuntimeInfo {
	maxC := inst.Config.MaxCharges
	if maxC <= 0 {
		maxC = 1
	}
	return &clientpb.AbilityRuntimeInfo{
		AbilityId:          inst.Config.Id,
		Slot:               inst.Config.Slot,
		CdEndMs:            inst.CdEndMs,
		CdTotalMs:          inst.CdTotalMs,
		Charges:            inst.Charges,
		MaxCharges:         maxC,
		ChargeRecoverEndMs: inst.ChargeRecoverEndMs,
		ComboStage:         inst.ComboStage,
		ComboExpireMs:      inst.ComboExpireMs,
		ToggleActive:       inst.ToggleActive,
		IsCasting:          inst.IsActive,
	}
}

/*
功能: ActiveCastingDebug 返回当前运行行为树的技能名与节点 ID（供 GAS 调试面板实时高亮）
*/
func (ac *AbilityComponent) ActiveCastingDebug() (string, string) {
	if ac.currentCasting != nil && ac.currentCasting.IsActive {
		return ac.currentCasting.Config.Name, ac.currentCasting.BT.ActiveNodeID()
	}
	for _, id := range ac.slotOrder {
		if inst := ac.id2InstanceMap[id]; inst != nil && inst.IsActive {
			return inst.Config.Name, inst.BT.ActiveNodeID()
		}
	}
	return "", ""
}

/*
功能: Get 按技能 ID 返回运行时实例
*/
func (ac *AbilityComponent) Get(abilityID int32) *AbilityInstance {
	return ac.id2InstanceMap[abilityID]
}

/*
功能: ConsumeDirty 读取并复位技能运行态脏标记
*/
func (ac *AbilityComponent) ConsumeDirty() bool {
	if !ac.dirty {
		return false
	}
	ac.dirty = false
	return true
}

// ==================== 5 大 GAS 原型行为树自动构树工厂（100% Excel 配置驱动） ====================

/*
功能: buildExecutionTree 根据 Excel AbilityConfig.Archetype 自动组装标准行为树（对标老李 Active/Combo/Projectile/Toggle/Sacrifice）
*/
func (ac *AbilityComponent) buildExecutionTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	switch cfg.Archetype {
	case "COMBO":
		return ac.buildComboTree(inst)
	case "PROJECTILE":
		return ac.buildProjectileTree(inst)
	case "TOGGLE":
		return ac.buildToggleTree(inst)
	case "SACRIFICE":
		return ac.buildSacrificeTree(inst)
	default: // ACTIVE
		return ac.buildActiveTree(inst)
	}
}

/*
功能: buildActiveTree 标准主动技能树：PlayAnim -> Wait(前摇) -> CommitCooldown -> CommitCost -> TargetSearch & ApplyEffects / SpawnMagicField -> Wait(后摇)
*/
func (ac *AbilityComponent) buildActiveTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	nodes := make([]bt.Node, 0, 7)

	nodes = append(nodes, bt.NewAction("face_and_cue", func(bb *bt.Blackboard) bt.Status {
		ac.faceAim(inst, bb)
		if cfg.CueId != "" {
			ac.emitAbilityCue(inst, bb)
		}
		return bt.StatusSuccess
	}))
	if cfg.PreCastMs > 0 {
		nodes = append(nodes, bt.NewWait("pre_cast_delay", float64(cfg.PreCastMs)/1000.0))
	}
	nodes = append(nodes, bt.NewAction("commit_cooldown_and_cost", func(_ *bt.Blackboard) bt.Status {
		return ac.commitCooldownAndCost(inst)
	}))
	nodes = append(nodes, bt.NewAction("execute_ability_effects", func(bb *bt.Blackboard) bt.Status {
		ac.executeSelfAndTargetEffects(inst, bb, cfg.TargetEffectIds)
		if cfg.MagicFieldId > 0 {
			aimX, aimY := ac.clampedAimPoint(inst, bb)
			ac.engine.Carriers().SpawnMagicField(ac.owner, cfg.MagicFieldId, aimX, aimY, ac.engine.World().NowMillis())
		}
		return bt.StatusSuccess
	}))
	if cfg.PostCastMs > 0 {
		nodes = append(nodes, bt.NewWait("post_cast_delay", float64(cfg.PostCastMs)/1000.0))
	}
	return bt.NewSequence("active_sequence", nodes...)
}

/*
功能: buildComboTree 连击技能树（对标老李 ComboAbilityDefinition）：每段攻击后进入 BTWaitSignal 监听连击输入，超时或打满全段自动进入冷却
*/
func (ac *AbilityComponent) buildComboTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	steps := cfg.ComboStepEffects
	if len(steps) == 0 {
		steps = cfg.TargetEffectIds
	}
	windowSec := float64(cfg.ComboWindowMs) / 1000.0
	if windowSec <= 0.2 {
		windowSec = 1.2
	}

	nodes := make([]bt.Node, 0, len(steps)*3+2)
	for idx, effID := range steps {
		stepIdx := idx
		stepEff := effID
		nodes = append(nodes, bt.NewAction(fmt.Sprintf("combo_step_%d", stepIdx+1), func(bb *bt.Blackboard) bt.Status {
			ac.faceAim(inst, bb)
			if stepIdx == 0 {
				if ac.commitCostOnly(inst) != bt.StatusSuccess {
					return bt.StatusFailure
				}
			}
			inst.ComboStage = int32(stepIdx + 1)
			ac.executeSelfAndTargetEffects(inst, bb, []int32{stepEff})
			if stepIdx < len(steps)-1 {
				inst.ComboExpireMs = ac.engine.World().NowMillis() + int64(windowSec*1000)
			} else {
				inst.ComboStage = 0
				inst.ComboExpireMs = 0
				ac.commitCooldownOnly(inst)
			}
			ac.dirty = true
			return bt.StatusSuccess
		}))
		if cfg.PostCastMs > 0 {
			nodes = append(nodes, bt.NewWait(fmt.Sprintf("combo_recover_%d", stepIdx+1), float64(cfg.PostCastMs)/1000.0))
		}
		if stepIdx < len(steps)-1 {
			nodes = append(nodes, bt.NewWaitSignal(fmt.Sprintf("combo_window_%d", stepIdx+1), "event_input_received", windowSec))
		}
	}
	return bt.NewSequence("combo_sequence", nodes...)
}

/*
功能: buildProjectileTree 投射物技能树（支持单发直线与扇形多连发追踪弹道，自动注入天赋追加弹头）
*/
func (ac *AbilityComponent) buildProjectileTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	nodes := make([]bt.Node, 0, 5)
	nodes = append(nodes, bt.NewAction("face_and_cast_cue", func(bb *bt.Blackboard) bt.Status {
		ac.faceAim(inst, bb)
		if cfg.CueId != "" {
			ac.emitAbilityCue(inst, bb)
		}
		return bt.StatusSuccess
	}))
	if cfg.PreCastMs > 0 {
		nodes = append(nodes, bt.NewWait("pre_cast_delay", float64(cfg.PreCastMs)/1000.0))
	}
	nodes = append(nodes, bt.NewAction("commit_cooldown_and_cost", func(_ *bt.Blackboard) bt.Status {
		return ac.commitCooldownAndCost(inst)
	}))
	nodes = append(nodes, bt.NewAction("spawn_projectile", func(bb *bt.Blackboard) bt.Status {
		dirX := bb.GetFloat32("dir_x")
		dirY := bb.GetFloat32("dir_y")
		if dirX == 0 && dirY == 0 {
			dirX = float32(math.Cos(float64(ac.owner.Facing)))
			dirY = float32(math.Sin(float64(ac.owner.Facing)))
		}
		count := int(cfg.ProjectileCount)
		if count <= 0 {
			count = 1
		}
		baseAngle := math.Atan2(float64(dirY), float64(dirX))
		spreadRad := float64(cfg.SpreadAngle) * math.Pi / 180.0
		nowMs := ac.engine.World().NowMillis()
		for i := 0; i < count; i++ {
			angle := baseAngle
			if count > 1 && spreadRad > 0 {
				angle = baseAngle - spreadRad/2.0 + spreadRad*float64(i)/float64(count-1)
			}
			ac.engine.Carriers().SpawnProjectile(ac.owner, cfg.Id, cfg.ProjectileId, float32(math.Cos(angle)), float32(math.Sin(angle)), nowMs)
		}
		return bt.StatusSuccess
	}))
	if cfg.PostCastMs > 0 {
		nodes = append(nodes, bt.NewWait("post_cast_delay", float64(cfg.PostCastMs)/1000.0))
	}
	return bt.NewSequence("projectile_sequence", nodes...)
}

/*
功能: buildToggleTree 开关技能树（对标老李 ToggleAbilityDefinition：挂载开关 Status 并支持再次按键关闭）
*/
func (ac *AbilityComponent) buildToggleTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	return bt.NewSequence("toggle_sequence",
		bt.NewAction("activate_toggle_statuses", func(_ *bt.Blackboard) bt.Status {
			if ac.commitCostOnly(inst) != bt.StatusSuccess {
				inst.ToggleActive = false
				return bt.StatusFailure
			}
			nowMs := ac.engine.World().NowMillis()
			for _, stID := range cfg.ToggleStatusIds {
				ac.owner.Statuses.ApplyStatus(stID, ac.owner, 1, nowMs)
			}
			ac.dirty = true
			return bt.StatusSuccess
		}),
	)
}

/*
功能: buildSacrificeTree 献祭光环技能树（对标老李 SacrificeAbilityDefinition：Toggle + BTRepeatPeriodic 周期扣血并灼烧周围敌人）
*/
func (ac *AbilityComponent) buildSacrificeTree(inst *AbilityInstance) bt.Node {
	cfg := inst.Config
	periodSec := float64(cfg.PeriodMs) / 1000.0
	if periodSec <= 0.1 {
		periodSec = 0.6
	}
	return bt.NewSequence("sacrifice_sequence",
		bt.NewAction("activate_sacrifice_aura", func(_ *bt.Blackboard) bt.Status {
			if ac.commitCostOnly(inst) != bt.StatusSuccess {
				inst.ToggleActive = false
				return bt.StatusFailure
			}
			nowMs := ac.engine.World().NowMillis()
			for _, stID := range cfg.ToggleStatusIds {
				ac.owner.Statuses.ApplyStatus(stID, ac.owner, 1, nowMs)
			}
			ac.dirty = true
			return bt.StatusSuccess
		}),
		bt.NewRepeatPeriodic("sacrifice_periodic_tick", periodSec, bt.NewAction("sacrifice_burn_pulse", func(bb *bt.Blackboard) bt.Status {
			if !inst.ToggleActive || !ac.owner.Alive {
				return bt.StatusFailure
			}
			tickMana := float64(cfg.ManaCost) * 0.5
			if (cfg.HpCost > 0 && ac.owner.Attrs.HP() <= float64(cfg.HpCost)+1) || (tickMana > 0 && ac.owner.Attrs.MP() < tickMana) {
				ac.deactivateToggle(inst, ac.engine.World().NowMillis())
				return bt.StatusFailure
			}
			if cfg.HpCost > 0 {
				ac.owner.Attrs.ModifyHP(-float64(cfg.HpCost))
				ac.engine.World().NotifyUnitStatDirty(ac.owner)
			}
			if tickMana > 0 {
				ac.owner.Attrs.ModifyMP(-tickMana)
				ac.engine.World().NotifyUnitStatDirty(ac.owner)
			}
			ac.executeSelfAndTargetEffects(inst, bb, cfg.TargetEffectIds)
			ac.engine.World().EmitCue(&clientpb.GameplayCueEvent{
				CueId:          cfg.CueId,
				SourceEntityId: ac.owner.EntityID,
				X:              ac.owner.X,
				Y:              ac.owner.Y,
				Radius:         float32(cfg.AoeRadius),
				DurationMs:     450,
			})
			return bt.StatusSuccess
		})),
	)
}

// ==================== 行为树动作辅助方法 ====================

func (ac *AbilityComponent) deactivateToggle(inst *AbilityInstance, nowMs int64) {
	inst.ToggleActive = false
	inst.IsActive = false
	inst.BT.Reset()
	for _, stID := range inst.Config.ToggleStatusIds {
		ac.owner.Statuses.RemoveStatus(stID, false, nowMs)
	}
	ac.commitCooldownOnly(inst)
	ac.dirty = true
}

func (ac *AbilityComponent) finishAbility(inst *AbilityInstance) {
	inst.IsActive = false
	if inst.Config.Archetype == "COMBO" {
		if inst.ComboStage > 0 {
			ac.commitCooldownOnly(inst)
		}
		inst.ComboStage = 0
		inst.ComboExpireMs = 0
	}
	inst.BT.Reset()
	if ac.currentCasting == inst {
		ac.currentCasting = nil
	}
	ac.dirty = true
}

func (ac *AbilityComponent) commitCooldownAndCost(inst *AbilityInstance) bt.Status {
	if ac.commitCostOnly(inst) != bt.StatusSuccess {
		return bt.StatusFailure
	}
	ac.commitCooldownOnly(inst)
	return bt.StatusSuccess
}

func (ac *AbilityComponent) commitCostOnly(inst *AbilityInstance) bt.Status {
	cfg := inst.Config
	if cfg.ManaCost > 0 {
		if ac.owner.Attrs.MP() < float64(cfg.ManaCost) {
			return bt.StatusFailure
		}
		ac.owner.Attrs.ModifyMP(-float64(cfg.ManaCost))
		ac.engine.World().NotifyUnitStatDirty(ac.owner)
	}
	if cfg.HpCost > 0 && cfg.Archetype != "SACRIFICE" {
		if ac.owner.Attrs.HP() <= float64(cfg.HpCost) {
			return bt.StatusFailure
		}
		ac.owner.Attrs.ModifyHP(-float64(cfg.HpCost))
		ac.engine.World().NotifyUnitStatDirty(ac.owner)
	}
	return bt.StatusSuccess
}

func (ac *AbilityComponent) commitCooldownOnly(inst *AbilityInstance) {
	cfg := inst.Config
	nowMs := ac.engine.World().NowMillis()
	if cfg.MaxCharges > 1 {
		if inst.Charges > 0 {
			inst.Charges--
		}
		if inst.ChargeRecoverEndMs <= nowMs {
			recMs := ac.effectiveCooldownMs(cfg.Id, int64(cfg.ChargeRecoverMs))
			inst.ChargeRecoverEndMs = nowMs + recMs
		}
	} else if cfg.CooldownMs > 0 {
		cdMs := ac.effectiveCooldownMs(cfg.Id, int64(cfg.CooldownMs))
		inst.CdTotalMs = int32(cdMs)
		inst.CdEndMs = nowMs + cdMs
	}
	ac.dirty = true
}

func (ac *AbilityComponent) effectiveCooldownMs(abilityID int32, rawMs int64) int64 {
	if rawMs <= 0 {
		return 0
	}
	cdrPct := ac.owner.Attrs.Get(attribute.AttrCdrPct)
	if ac.owner.Talents != nil {
		cdrPct += float64(ac.owner.Talents.CdReducePct(abilityID))
	}
	if cdrPct > 500 {
		cdrPct = 500
	}
	return int64(float64(rawMs) * (1.0 - cdrPct/1000.0))
}

func (ac *AbilityComponent) executeSelfAndTargetEffects(inst *AbilityInstance, bb *bt.Blackboard, targetEffIDs []int32) {
	cfg := inst.Config
	nowMs := ac.engine.World().NowMillis()
	aimX, aimY := ac.clampedAimPoint(inst, bb)
	dirX := bb.GetFloat32("dir_x")
	dirY := bb.GetFloat32("dir_y")

	// 1. 先执行 SelfEffectIds（例如跳斩突进位移、战吼增益、暗影瞬步无敌、圣光净化自身）
	for _, effID := range cfg.SelfEffectIds {
		ac.engine.ExecuteEffect(effID, &EffectContext{
			Engine:    ac.engine,
			Caster:    ac.owner,
			Target:    ac.owner,
			AbilityID: cfg.Id,
			AimX:      aimX,
			AimY:      aimY,
			DirX:      dirX,
			DirY:      dirY,
			NowMs:     nowMs,
		})
	}

	// 2. 根据几何策略检索目标并执行 TargetEffectIds
	if len(targetEffIDs) == 0 {
		return
	}
	centerX, centerY := ac.owner.X, ac.owner.Y
	if cfg.PreviewType == "CIRCLE" && cfg.CastRange > 0 {
		centerX, centerY = aimX, aimY
	}
	var targets []*CombatUnit
	switch cfg.PreviewType {
	case "SECTOR":
		radius := float32(cfg.AoeRadius)
		if radius <= 0 {
			radius = float32(cfg.CastRange)
		}
		angle := float32(cfg.AoeAngle)
		if angle <= 0 {
			angle = 120
		}
		targets = ac.engine.FindTargetsInSector(ac.owner, radius, angle, cfg.TargetFaction)
	default:
		radius := float32(cfg.AoeRadius)
		if radius <= 0 {
			radius = 150
		}
		targets = ac.engine.FindTargetsInCircle(ac.owner, centerX, centerY, radius, cfg.TargetFaction)
	}

	for _, t := range targets {
		if t.EntityID == ac.owner.EntityID && cfg.TargetFaction == "ALLY" && len(cfg.SelfEffectIds) > 0 {
			// 避免如神圣庇护/圣光净化对自身重复叠加执行
			continue
		}
		for _, effID := range targetEffIDs {
			ac.engine.ExecuteEffect(effID, &EffectContext{
				Engine:    ac.engine,
				Caster:    ac.owner,
				Target:    t,
				AbilityID: cfg.Id,
				AimX:      centerX,
				AimY:      centerY,
				DirX:      dirX,
				DirY:      dirY,
				NowMs:     nowMs,
			})
		}
	}
}

func (ac *AbilityComponent) injectCastContext(inst *AbilityInstance, castCtx CastContext) {
	inst.Blackboard.Set("target_entity_id", int(castCtx.TargetEntityID))
	inst.Blackboard.Set("aim_x", castCtx.AimX)
	inst.Blackboard.Set("aim_y", castCtx.AimY)
	inst.Blackboard.Set("dir_x", castCtx.DirX)
	inst.Blackboard.Set("dir_y", castCtx.DirY)
}

func (ac *AbilityComponent) faceAim(inst *AbilityInstance, bb *bt.Blackboard) {
	dx := bb.GetFloat32("dir_x")
	dy := bb.GetFloat32("dir_y")
	if dx == 0 && dy == 0 {
		ax := bb.GetFloat32("aim_x")
		ay := bb.GetFloat32("aim_y")
		if ax != 0 || ay != 0 {
			dx = ax - ac.owner.X
			dy = ay - ac.owner.Y
		}
	}
	if dx != 0 || dy != 0 {
		ac.owner.Facing = float32(math.Atan2(float64(dy), float64(dx)))
		ac.owner.MoveDirty = true
	}
}

func (ac *AbilityComponent) clampedAimPoint(inst *AbilityInstance, bb *bt.Blackboard) (float32, float32) {
	ax := bb.GetFloat32("aim_x")
	ay := bb.GetFloat32("aim_y")
	if ax == 0 && ay == 0 {
		return ac.owner.X, ac.owner.Y
	}
	maxRange := float32(inst.Config.CastRange)
	if maxRange <= 0 {
		return ac.owner.X, ac.owner.Y
	}
	dx := ax - ac.owner.X
	dy := ay - ac.owner.Y
	d := float32(math.Hypot(float64(dx), float64(dy)))
	if d > maxRange && d > 0 {
		ax = ac.owner.X + (dx/d)*maxRange
		ay = ac.owner.Y + (dy/d)*maxRange
	}
	return ax, ay
}

func (ac *AbilityComponent) emitAbilityCue(inst *AbilityInstance, bb *bt.Blackboard) {
	aimX, aimY := ac.clampedAimPoint(inst, bb)
	x, y := ac.owner.X, ac.owner.Y
	toX, toY := float32(0), float32(0)
	switch inst.Config.PreviewType {
	case "CIRCLE":
		x, y = aimX, aimY
	case "LINE", "CURSOR":
		toX, toY = aimX, aimY
	}
	ac.engine.World().EmitCue(&clientpb.GameplayCueEvent{
		CueId:          inst.Config.CueId,
		SourceEntityId: ac.owner.EntityID,
		X:              x,
		Y:              y,
		ToX:            toX,
		ToY:            toY,
		Radius:         float32(inst.Config.AoeRadius),
		Angle:          ac.owner.Facing,
		DurationMs:     480,
	})
}

func (ac *AbilityComponent) rebuildSlotOrder() {
	list := make([]*AbilityInstance, 0, len(ac.id2InstanceMap))
	for _, inst := range ac.id2InstanceMap {
		list = append(list, inst)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Config.Slot != list[j].Config.Slot {
			return list[i].Config.Slot < list[j].Config.Slot
		}
		return list[i].Config.Id < list[j].Config.Id
	})
	ac.slotOrder = make([]int32, 0, len(list))
	for _, inst := range list {
		ac.slotOrder = append(ac.slotOrder, inst.Config.Id)
	}
}
