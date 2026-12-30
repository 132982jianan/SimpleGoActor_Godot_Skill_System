package engine

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"

	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/attribute"
	"simplegoactor/server/game/modules/gas/eventbus"
)

/*
GAS 效果执行上下文（运行于 MapActor 单 goroutine 内）
*/
type EffectContext struct {
	Engine        *GasEngine          //GAS 引擎引用
	Caster        *CombatUnit         //施法者/效果来源
	Target        *CombatUnit         //目标实体
	AbilityID     int32               //触发技能 ID（周期 Buff 跳伤为 0）
	StatusID      int32               //所属 Status ID（非状态效果为 0）
	StatusStacks  int32               //状态叠加层数（默认 1）
	SourceKey     string              //属性修饰器回滚键
	SourceLabel   string              //修饰器可读名称
	AimX          float32             //施法落点/方向目标 X
	AimY          float32             //施法落点/方向目标 Y
	DirX          float32             //施法单位方向 X
	DirY          float32             //施法单位方向 Y
	DamageScale   float64             //链式弹射衰减或特殊倍率（0 表示 1.0）
	NowMs         int64               //当前逻辑时间戳
	ChainDepth    int32               //事件递归深度（防反伤/被动死循环）
	IncomingEvent *eventbus.GameEvent //事件监听触发时携带的原始事件
}

/*
功能: ExecuteEffect 按 Luban EffectConfig 配置驱动执行原子效果、过滤校验、标签连携/免疫与递归子效果
*/
func (e *GasEngine) ExecuteEffect(effectID int32, ctx *EffectContext) {
	if ctx == nil || ctx.Caster == nil || ctx.Target == nil {
		return
	}
	cfg := e.tables.TbEffectConfig.Get(effectID)
	if cfg == nil {
		return
	}
	if ctx.ChainDepth > e.world.MaxChainDepth() {
		return
	}

	// 1. 阵营过滤器校验（SELF / ENEMY / ALLY / ALL）
	if !e.matchFaction(ctx.Caster, ctx.Target, cfg.TargetFaction) {
		return
	}

	// 2. 安全区拦截敌方伤害与负面效果
	if e.world.IsSafeZone() && cfg.TargetFaction == "ENEMY" && ctx.Caster.EntityID != ctx.Target.EntityID {
		return
	}

	// 3. 层级 Tag 阻止（免疫校验，如 state.invulnerable / state.super_armor）
	if len(cfg.TargetBlockedTags) > 0 && ctx.Target.Tags.HasAnyTag(cfg.TargetBlockedTags) {
		if cfg.EffectType == "APPLY_DAMAGE" || cfg.EffectType == "STATUS_TRANSFORM" {
			e.world.EmitHit(&clientpb.CombatHitEvent{
				SourceEntityId: ctx.Caster.EntityID,
				TargetEntityId: ctx.Target.EntityID,
				AbilityId:      ctx.AbilityID,
				IsImmune:       true,
				Label:          "免疫",
			})
		}
		return
	}

	// 4. 层级 Tag 必需（连携校验，如 status.freeze 触发碎冰暴伤、status.poison 触发毒转燃）
	if len(cfg.TargetRequiredTags) > 0 && !ctx.Target.Tags.HasAllTags(cfg.TargetRequiredTags) {
		if cfg.EffectType == "STATUS_TRANSFORM" {
			e.world.EmitHit(&clientpb.CombatHitEvent{
				SourceEntityId: ctx.Caster.EntityID,
				TargetEntityId: ctx.Target.EntityID,
				AbilityId:      ctx.AbilityID,
				Label:          "需先叠毒!",
			})
		}
		return
	}

	// 5. 分发 13 类纯数据驱动原子效果执行器
	switch cfg.EffectType {
	case "APPLY_DAMAGE":
		e.execApplyDamage(cfg, ctx)
	case "APPLY_STATUS":
		e.execApplyStatus(cfg, ctx)
	case "ATTRIBUTE_MODIFIER":
		e.execAttributeModifier(cfg, ctx)
	case "DISPEL_STATUS":
		e.execDispelStatus(cfg, ctx)
	case "MODIFY_INCOMING_DAMAGE":
		e.execModifyIncomingDamage(cfg, ctx)
	case "MODIFY_VITAL":
		e.execModifyVital(cfg, ctx)
	case "SINGLE_FRAME_MOTION":
		e.execSingleFrameMotion(cfg, ctx)
	case "SPAWN_MAGIC_FIELD":
		e.execSpawnMagicField(cfg, ctx)
	case "STATUS_TRANSFORM":
		e.execStatusTransform(cfg, ctx)
	case "TAUNT":
		e.execTaunt(cfg, ctx)
	case "REDUCE_COOLDOWN":
		e.execReduceCooldown(cfg, ctx)
	case "ADD_SHIELD":
		e.execAddShield(cfg, ctx)
	case "AURA_PULSE":
		e.execAuraPulse(cfg, ctx)
	}

	// 6. 触发本效果配置的独立 Cue 表现
	if cfg.CueId != "" {
		e.world.EmitCue(&clientpb.GameplayCueEvent{
			CueId:          cfg.CueId,
			SourceEntityId: ctx.Caster.EntityID,
			TargetEntityId: ctx.Target.EntityID,
			X:              ctx.Target.X,
			Y:              ctx.Target.Y,
			Radius:         110,
			DurationMs:     500,
		})
	}

	// 7. 递归执行 SubEffects 效果组合
	for _, subID := range cfg.SubEffectIds {
		if subID > 0 {
			e.ExecuteEffect(subID, ctx)
		}
	}
}

/*
功能: execApplyDamage 统一伤害管线（攻防穿透 -> 天赋加成 -> 暴击 -> 受击事件改伤/反伤 -> 护盾吸收 -> 扣血 -> 吸血 -> 不屈免死 -> 死亡）
*/
func (e *GasEngine) execApplyDamage(cfg *xls.EffectConfig, ctx *EffectContext) {
	if !ctx.Target.Alive {
		return
	}
	// params: damageType(PHYS/MAGIC/TRUE)|multPct|flat|ignoreArmorPct|bonusCritPct|lifestealPct
	dmgType := paramStr(cfg.Params, 0, "PHYS")
	multPct := paramFloat(cfg.Params, 1, 1000)
	flat := paramFloat(cfg.Params, 2, 0)
	ignoreArmorPct := paramFloat(cfg.Params, 3, 0)
	bonusCritPct := paramFloat(cfg.Params, 4, 0)
	lifestealPct := paramFloat(cfg.Params, 5, 0)

	// 1. 计算基础攻击与天赋增伤倍率
	atk := ctx.Caster.Attrs.Get(attribute.AttrPhyAttack)
	if dmgType == "MAGIC" {
		atk = ctx.Caster.Attrs.Get(attribute.AttrMagicAttack)
	}
	if ctx.AbilityID > 0 && ctx.Caster.Talents != nil {
		multPct += float64(ctx.Caster.Talents.DamageBonusPct(ctx.AbilityID))
	}
	stacks := float64(1)
	if ctx.StatusStacks > 1 {
		stacks = float64(ctx.StatusStacks)
	}
	rawDmg := (atk*(multPct/1000.0) + flat) * stacks
	if ctx.DamageScale > 0 {
		rawDmg *= ctx.DamageScale
	}

	// 2. 护甲减伤曲线（TRUE 真实伤害无视防御）
	if dmgType != "TRUE" {
		def := ctx.Target.Attrs.Get(attribute.AttrDefense)
		effDef := def * math.Max(0, 1.0-ignoreArmorPct/1000.0)
		armorFactor := math.Max(0.20, 1.0-effDef/(effDef+120.0))
		rawDmg *= armorFactor
	}

	// 3. 暴击判定
	critRate := ctx.Caster.Attrs.Get(attribute.AttrCritRate) + bonusCritPct
	isCrit := false
	if critRate > 0 && float64(rand.IntN(1000)) < critRate {
		isCrit = true
		critMult := float64(e.world.DefaultCritMultPct()) / 1000.0
		if critMult < 1.2 {
			critMult = 1.75
		}
		rawDmg *= critMult
	}

	// 4. 轻微数值浮动（±5%）
	rawDmg *= 0.95 + rand.Float64()*0.10
	if rawDmg < 1 {
		rawDmg = 1
	}

	// 5. 交由核心结算函数处理事件改伤、护盾、吸血、反伤与死亡
	label := ""
	if len(cfg.TargetRequiredTags) > 0 {
		label = cfg.Name + "!"
	}
	e.applyFinalDamage(ctx.Caster, ctx.Target, ctx.AbilityID, dmgType, rawDmg, isCrit, false, lifestealPct, label, ctx.ChainDepth, ctx.NowMs)
}

/*
功能: applyFinalDamage 执行最终扣血、事件减伤/反伤、护盾优先吸收、不屈免死与死亡触发
*/
func (e *GasEngine) applyFinalDamage(
	attacker *CombatUnit,
	target *CombatUnit,
	abilityID int32,
	dmgType string,
	dmg float64,
	isCrit bool,
	isReflect bool,
	lifestealPct float64,
	label string,
	chainDepth int32,
	nowMs int64,
) {
	if !target.Alive {
		return
	}
	if target.Tags.HasTag("state.invulnerable", true) {
		e.world.EmitHit(&clientpb.CombatHitEvent{
			SourceEntityId: attacker.EntityID,
			TargetEntityId: target.EntityID,
			AbilityId:      abilityID,
			IsImmune:       true,
			DamageType:     dmgType,
			Label:          "无敌免疫",
		})
		return
	}

	// 1. 触发受击事件监听（如狂战士铁壁护盾减伤40%、圣骑士荆棘反伤35%、牧师/战士半血以下被动）
	finalDmg := dmg
	reflectPct := 0.0
	if chainDepth < e.world.MaxChainDepth() {
		e.eventBus.Emit(&eventbus.GameEvent{
			Type:          "damage_incoming",
			EntityID:      target.EntityID,
			OtherEntityID: attacker.EntityID,
			AbilityID:     abilityID,
			DamageValue:   finalDmg,
			ModifiedDmg:   &finalDmg,
			ReflectPctOut: &reflectPct,
			ChainDepth:    chainDepth,
			Detail:        fmt.Sprintf("from=%s dmg=%.0f", attacker.Name, finalDmg),
		})
		hpRatio := target.Attrs.HP() / math.Max(1, target.Attrs.Get(attribute.AttrMaxHealth))
		if hpRatio <= 0.50 {
			e.eventBus.Emit(&eventbus.GameEvent{
				Type:          "damage_incoming_low_hp",
				EntityID:      target.EntityID,
				OtherEntityID: attacker.EntityID,
				AbilityID:     abilityID,
				DamageValue:   finalDmg,
				ModifiedDmg:   &finalDmg,
				ChainDepth:    chainDepth,
				Detail:        fmt.Sprintf("lowHp=%.0f%%", hpRatio*100),
			})
		}
	}
	if finalDmg < 0 {
		finalDmg = 0
	}

	// 2. 护盾优先吸收（护盾击破后自动移除所属 Status 并触发 RemoveEffects 如圣光震爆）
	absorbed, brokenStatusIDs := target.Attrs.AbsorbDamage(finalDmg)
	hpDmg := finalDmg - absorbed
	if hpDmg < 0 {
		hpDmg = 0
	}
	for _, stID := range brokenStatusIDs {
		target.Statuses.RemoveStatus(stID, true, nowMs)
	}
	// 若受击事件或破盾联动期间已触发无敌状态（如圣骑士不屈圣契免死），本次剩余伤害免疫
	if !target.Alive || target.Tags.HasTag("state.invulnerable", true) {
		return
	}

	// 3. 扣减生命值并检测不屈免死事件（before_fatal）
	killed := false
	if hpDmg > 0 {
		if target.Attrs.HP()-hpDmg <= 0 {
			fatalSaved := false
			e.eventBus.Emit(&eventbus.GameEvent{
				Type:          "before_fatal",
				EntityID:      target.EntityID,
				OtherEntityID: attacker.EntityID,
				FatalSavedOut: &fatalSaved,
				ChainDepth:    chainDepth,
				Detail:        "致命伤害检测",
			})
			if fatalSaved {
				target.Attrs.SetHP(1)
				label = "不屈免死!"
			} else {
				target.Attrs.SetHP(0)
				killed = true
			}
		} else {
			target.Attrs.ModifyHP(-hpDmg)
		}
	}

	// 4. 攻击者吸血回复（受重伤 status.grievous 减半影响）
	lifestealVal := 0
	if lifestealPct > 0 && hpDmg > 0 && attacker.Alive && attacker.EntityID != target.EntityID {
		healAmt := hpDmg * (lifestealPct / 1000.0)
		if attacker.Tags.HasTag("status.grievous", true) {
			healAmt *= 0.5
		}
		actual := attacker.Attrs.ModifyHP(healAmt)
		lifestealVal = int(math.Round(actual))
		if actual > 0 {
			e.world.NotifyUnitStatDirty(attacker)
		}
	}

	// 5. 广播命中飘字与通知血条变更
	e.world.EmitHit(&clientpb.CombatHitEvent{
		SourceEntityId: attacker.EntityID,
		TargetEntityId: target.EntityID,
		AbilityId:      abilityID,
		Value:          int32(math.Round(hpDmg + absorbed)),
		IsHeal:         false,
		IsCrit:         isCrit,
		IsReflect:      isReflect,
		Absorbed:       int32(math.Round(absorbed)),
		Lifesteal:      int32(lifestealVal),
		DamageType:     dmgType,
		Killed:         killed,
		Label:          label,
	})
	e.world.NotifyUnitStatDirty(target)

	// 6. 触发暴击事件（如暗影毒刃暴击回蓝）
	if isCrit && attacker.Alive && chainDepth < e.world.MaxChainDepth() {
		e.eventBus.Emit(&eventbus.GameEvent{
			Type:          "crit_hit",
			EntityID:      attacker.EntityID,
			OtherEntityID: target.EntityID,
			AbilityID:     abilityID,
			ChainDepth:    chainDepth,
			Detail:        fmt.Sprintf("target=%s", target.Name),
		})
	}

	// 7. 反伤结算（isReflect=true 严禁递归反伤，杜绝双圣骑士互弹死循环）
	if reflectPct > 0 && !isReflect && attacker.Alive && attacker.EntityID != target.EntityID && chainDepth < e.world.MaxChainDepth() {
		reflectDmg := finalDmg * (reflectPct / 1000.0)
		if reflectDmg >= 1 && !attacker.Tags.HasTag("state.invulnerable", true) {
			e.applyFinalDamage(target, attacker, 0, "TRUE", reflectDmg, false, true, 0, "反伤", chainDepth+1, nowMs)
		}
	}

	// 8. 击杀与死亡处理
	if killed {
		target.Alive = false
		target.Abilities.CancelActive()
		target.Statuses.ClearOnDeath(nowMs)
		e.eventBus.Emit(&eventbus.GameEvent{
			Type:          "entity_killed",
			EntityID:      attacker.EntityID,
			OtherEntityID: target.EntityID,
			AbilityID:     abilityID,
			Detail:        fmt.Sprintf("killed %s", target.Name),
		})
		e.world.OnUnitKilled(attacker, target)
	}
}

/*
功能: execApplyStatus 施加指定 ID 与层数的 Status
*/
func (e *GasEngine) execApplyStatus(cfg *xls.EffectConfig, ctx *EffectContext) {
	statusID := int32(paramInt(cfg.Params, 0, 0))
	stacks := int32(paramInt(cfg.Params, 1, 1))
	if statusID <= 0 {
		return
	}
	ctx.Target.Statuses.ApplyStatus(statusID, ctx.Caster, stacks, ctx.NowMs)
}

/*
功能: execAttributeModifier 向目标添加按 SourceKey 绑定的可回滚属性 Modifier（支持层数倍率）
*/
func (e *GasEngine) execAttributeModifier(cfg *xls.EffectConfig, ctx *EffectContext) {
	attrID := paramStr(cfg.Params, 0, "")
	op := attribute.ModifierOp(paramStr(cfg.Params, 1, "ADD"))
	val := paramFloat(cfg.Params, 2, 0)
	if attrID == "" {
		return
	}
	stacks := float64(1)
	if ctx.StatusStacks > 1 {
		stacks = float64(ctx.StatusStacks)
	}
	srcKey := ctx.SourceKey
	if srcKey == "" {
		srcKey = fmt.Sprintf("effect:%d", cfg.Id)
	}
	label := ctx.SourceLabel
	if label == "" {
		label = cfg.Name
	}
	ctx.Target.Attrs.AddModifier(attribute.AttributeModifier{
		AttrID:   attrID,
		Op:       op,
		Value:    val * stacks,
		SourceID: srcKey,
		Label:    label,
	})
	e.world.NotifyUnitStatDirty(ctx.Target)
}

/*
功能: execDispelStatus 按父标签继承树驱散目标身上的负面/控制状态（如 status.debuff 一键清 burn/poison/freeze/stun/root）
*/
func (e *GasEngine) execDispelStatus(cfg *xls.EffectConfig, ctx *EffectContext) {
	tagID := paramStr(cfg.Params, 0, "status.debuff")
	maxCount := int32(paramInt(cfg.Params, 1, 5))
	removed := ctx.Target.Statuses.RemoveStatusesByTag(tagID, maxCount, ctx.NowMs)
	if removed > 0 {
		e.world.EmitHit(&clientpb.CombatHitEvent{
			SourceEntityId: ctx.Caster.EntityID,
			TargetEntityId: ctx.Target.EntityID,
			AbilityId:      ctx.AbilityID,
			IsHeal:         true,
			Label:          fmt.Sprintf("净化×%d", removed),
		})
	}
}

/*
功能: execModifyIncomingDamage 在受击事件回调中改写即将承受的伤害与反伤比例（对标老李 ge_modify_incoming_damage）
*/
func (e *GasEngine) execModifyIncomingDamage(cfg *xls.EffectConfig, ctx *EffectContext) {
	if ctx.IncomingEvent == nil || ctx.IncomingEvent.ModifiedDmg == nil {
		return
	}
	reductionPct := paramFloat(cfg.Params, 0, 0)
	reflectPct := paramFloat(cfg.Params, 1, 0)
	if reductionPct > 0 {
		*ctx.IncomingEvent.ModifiedDmg *= math.Max(0.1, 1.0-reductionPct/1000.0)
	}
	if reflectPct > 0 && ctx.IncomingEvent.ReflectPctOut != nil {
		*ctx.IncomingEvent.ReflectPctOut += reflectPct
	}
}

/*
功能: execModifyVital 修改生命或法力（支持固定值、最大生命/法力千分比与法强倍率治疗，自动受重伤影响）
*/
func (e *GasEngine) execModifyVital(cfg *xls.EffectConfig, ctx *EffectContext) {
	if !ctx.Target.Alive {
		return
	}
	vitalID := paramStr(cfg.Params, 0, "health")
	mode := paramStr(cfg.Params, 1, "FLAT")
	val := paramFloat(cfg.Params, 2, 0)

	amount := val
	switch mode {
	case "MAX_PCT":
		if vitalID == "mana" {
			amount = ctx.Target.Attrs.Get(attribute.AttrMaxMana) * (val / 1000.0)
		} else {
			amount = ctx.Target.Attrs.Get(attribute.AttrMaxHealth) * (val / 1000.0)
		}
	case "ATTACK_PCT":
		atk := math.Max(ctx.Caster.Attrs.Get(attribute.AttrMagicAttack), ctx.Caster.Attrs.Get(attribute.AttrPhyAttack))
		amount = atk * (val / 1000.0)
	}

	if vitalID == "mana" {
		ctx.Target.Attrs.ModifyMP(amount)
		e.world.NotifyUnitStatDirty(ctx.Target)
		return
	}

	// 治疗加成与重伤减疗结算
	if amount > 0 {
		healBonus := ctx.Caster.Attrs.Get(attribute.AttrHealBonusPct)
		amount *= 1.0 + healBonus/1000.0
		if ctx.Target.Tags.HasTag("status.grievous", true) {
			amount *= 0.5
		}
	}
	actual := ctx.Target.Attrs.ModifyHP(amount)
	if actual > 0 {
		e.world.EmitHit(&clientpb.CombatHitEvent{
			SourceEntityId: ctx.Caster.EntityID,
			TargetEntityId: ctx.Target.EntityID,
			AbilityId:      ctx.AbilityID,
			Value:          int32(math.Round(actual)),
			IsHeal:         true,
		})
		e.world.NotifyUnitStatDirty(ctx.Target)
	}
}

/*
功能: execSingleFrameMotion 执行冲锋/瞬移/背刺/击退/聚怪牵引位移（全程射线防穿墙，击退撞墙触发额外眩晕）
*/
func (e *GasEngine) execSingleFrameMotion(cfg *xls.EffectConfig, ctx *EffectContext) {
	mode := paramStr(cfg.Params, 0, "DASH")
	dist := float32(paramFloat(cfg.Params, 1, 200))
	wallStunStatusID := int32(paramInt(cfg.Params, 2, 0))

	mover := ctx.Target
	fromX, fromY := mover.X, mover.Y
	var wantX, wantY float32

	switch mode {
	case "DASH", "BLINK":
		dx := ctx.AimX - fromX
		dy := ctx.AimY - fromY
		d := float32(math.Hypot(float64(dx), float64(dy)))
		if d < 1 {
			dx, dy, d = ctx.DirX, ctx.DirY, float32(math.Hypot(float64(ctx.DirX), float64(ctx.DirY)))
		}
		if d < 1 {
			dx, dy, d = float32(math.Cos(float64(mover.Facing))), float32(math.Sin(float64(mover.Facing))), 1
		}
		step := dist
		if mode == "DASH" && d < step {
			step = d
		}
		wantX = fromX + (dx/d)*step
		wantY = fromY + (dy/d)*step

	case "BEHIND_TARGET":
		// 查找瞄准点附近最近敌方，瞬移至其背后 45px
		enemies := e.FindTargetsInCircle(ctx.Caster, ctx.AimX, ctx.AimY, dist, "ENEMY")
		var chosen *CombatUnit
		bestD := float32(1e9)
		for _, en := range enemies {
			d := en.DistanceToPoint(ctx.AimX, ctx.AimY)
			if d < bestD {
				bestD = d
				chosen = en
			}
		}
		if chosen != nil {
			dx := chosen.X - fromX
			dy := chosen.Y - fromY
			d := float32(math.Hypot(float64(dx), float64(dy)))
			if d < 1 {
				d = 1
			}
			wantX = chosen.X + (dx/d)*45
			wantY = chosen.Y + (dy/d)*45
		} else {
			wantX = fromX + ctx.DirX*dist
			wantY = fromY + ctx.DirY*dist
		}

	case "KNOCKBACK":
		dx := fromX - ctx.Caster.X
		dy := fromY - ctx.Caster.Y
		d := float32(math.Hypot(float64(dx), float64(dy)))
		if d < 1 {
			dx, dy, d = float32(math.Cos(float64(ctx.Caster.Facing))), float32(math.Sin(float64(ctx.Caster.Facing))), 1
		}
		wantX = fromX + (dx/d)*dist
		wantY = fromY + (dy/d)*dist

	case "PULL":
		// 向施法落点中心聚拢
		dx := ctx.AimX - fromX
		dy := ctx.AimY - fromY
		d := float32(math.Hypot(float64(dx), float64(dy)))
		if d <= 20 {
			return
		}
		step := d * 0.85
		if step > dist {
			step = dist
		}
		wantX = fromX + (dx/d)*step
		wantY = fromY + (dy/d)*step
	}

	finalX, finalY, hitWall := e.world.RaycastMove(fromX, fromY, wantX, wantY)
	mover.X = finalX
	mover.Y = finalY
	mover.MoveDirty = true

	// 击退撞墙额外触发眩晕（如游侠震退射击撞竞技场罗马柱眩晕 1.5s）
	if mode == "KNOCKBACK" && hitWall && wallStunStatusID > 0 {
		mover.Statuses.ApplyStatus(wallStunStatusID, ctx.Caster, 1, ctx.NowMs)
		e.world.EmitHit(&clientpb.CombatHitEvent{
			SourceEntityId: ctx.Caster.EntityID,
			TargetEntityId: mover.EntityID,
			AbilityId:      ctx.AbilityID,
			Label:          "撞墙眩晕!",
		})
	}
}

/*
功能: execSpawnMagicField 在目标点生成指定配置的魔法场载具（如天赋爆裂火球追加余焰场）
*/
func (e *GasEngine) execSpawnMagicField(cfg *xls.EffectConfig, ctx *EffectContext) {
	fieldID := int32(paramInt(cfg.Params, 0, 0))
	if fieldID <= 0 {
		return
	}
	e.carriers.SpawnMagicField(ctx.Caster, fieldID, ctx.AimX, ctx.AimY, ctx.NowMs)
}

/*
功能: execStatusTransform 状态转化并引爆（完整复刻老李 ge_poison_to_burn：将目标中毒全部转化为灼烧并按层数引爆真伤）
*/
func (e *GasEngine) execStatusTransform(cfg *xls.EffectConfig, ctx *EffectContext) {
	fromStatusID := int32(paramInt(cfg.Params, 0, 0))
	toStatusID := int32(paramInt(cfg.Params, 1, 0))
	bonusDmgPerStackPct := paramFloat(cfg.Params, 2, 800)

	existing := ctx.Target.Statuses.Get(fromStatusID)
	if existing == nil || existing.Stacks <= 0 {
		return
	}
	stacks := existing.Stacks
	ctx.Target.Statuses.RemoveStatus(fromStatusID, false, ctx.NowMs)
	if toStatusID > 0 {
		ctx.Target.Statuses.ApplyStatus(toStatusID, ctx.Caster, stacks, ctx.NowMs)
	}
	atk := math.Max(ctx.Caster.Attrs.Get(attribute.AttrPhyAttack), ctx.Caster.Attrs.Get(attribute.AttrMagicAttack))
	multPct := bonusDmgPerStackPct
	if ctx.AbilityID > 0 && ctx.Caster.Talents != nil {
		multPct += float64(ctx.Caster.Talents.DamageBonusPct(ctx.AbilityID))
	}
	boomDmg := atk * (multPct / 1000.0) * float64(stacks)
	e.applyFinalDamage(ctx.Caster, ctx.Target, ctx.AbilityID, "TRUE", boomDmg, false, false, 0, fmt.Sprintf("毒转燃×%d!", stacks), ctx.ChainDepth, ctx.NowMs)
}

/*
功能: execTaunt 强制嘲讽目标锁定施法者
*/
func (e *GasEngine) execTaunt(cfg *xls.EffectConfig, ctx *EffectContext) {
	durMs := int64(paramInt(cfg.Params, 0, 4000))
	e.world.NotifyTaunt(ctx.Target, ctx.Caster, durMs)
	e.world.EmitHit(&clientpb.CombatHitEvent{
		SourceEntityId: ctx.Caster.EntityID,
		TargetEntityId: ctx.Target.EntityID,
		AbilityId:      ctx.AbilityID,
		Label:          "嘲讽!",
	})
}

/*
功能: execReduceCooldown 缩减目标单个或全部技能冷却
*/
func (e *GasEngine) execReduceCooldown(cfg *xls.EffectConfig, ctx *EffectContext) {
	targetAbID := int32(paramInt(cfg.Params, 0, 0))
	reduceMs := int64(paramInt(cfg.Params, 1, 0))
	reducePct := int32(paramInt(cfg.Params, 2, 0))
	ctx.Target.Abilities.ReduceCooldown(targetAbID, reduceMs, reducePct, ctx.NowMs)
	e.world.NotifyUnitAbilityDirty(ctx.Target)
}

/*
功能: execAddShield 为目标挂载吸收护盾（关联所属 StatusID）
*/
func (e *GasEngine) execAddShield(cfg *xls.EffectConfig, ctx *EffectContext) {
	flat := paramFloat(cfg.Params, 0, 0)
	maxHpPct := paramFloat(cfg.Params, 1, 0)
	atkPct := paramFloat(cfg.Params, 2, 0)
	atk := math.Max(ctx.Caster.Attrs.Get(attribute.AttrPhyAttack), ctx.Caster.Attrs.Get(attribute.AttrMagicAttack))
	amount := flat + ctx.Target.Attrs.Get(attribute.AttrMaxHealth)*(maxHpPct/1000.0) + atk*(atkPct/1000.0)
	var expireAt int64
	if st := ctx.Target.Statuses.Get(ctx.StatusID); st != nil {
		expireAt = st.ExpireAtMs
	}
	ctx.Target.Attrs.AddShield(ctx.StatusID, amount, expireAt)
	e.world.NotifyUnitStatDirty(ctx.Target)
}

/*
功能: execAuraPulse 周期光环脉冲，为周围指定阵营单位刷新增益状态
*/
func (e *GasEngine) execAuraPulse(cfg *xls.EffectConfig, ctx *EffectContext) {
	radius := float32(paramFloat(cfg.Params, 0, 260))
	faction := paramStr(cfg.Params, 1, "ALLY")
	statusID := int32(paramInt(cfg.Params, 2, 0))
	if statusID <= 0 {
		return
	}
	targets := e.FindTargetsInCircle(ctx.Caster, ctx.Caster.X, ctx.Caster.Y, radius, faction)
	for _, t := range targets {
		t.Statuses.ApplyStatus(statusID, ctx.Caster, 1, ctx.NowMs)
	}
}

/*
功能: matchFaction 校验目标是否符合效果配置的阵营过滤条件
*/
func (e *GasEngine) matchFaction(caster *CombatUnit, target *CombatUnit, faction string) bool {
	switch faction {
	case "SELF":
		return caster.EntityID == target.EntityID
	case "ALLY":
		return e.world.IsAlly(caster, target)
	case "ENEMY":
		return e.world.IsEnemy(caster, target)
	default: // ALL
		return true
	}
}

func paramStr(params []string, idx int, def string) string {
	if idx < 0 || idx >= len(params) || params[idx] == "" {
		return def
	}
	return params[idx]
}

func paramFloat(params []string, idx int, def float64) float64 {
	if idx < 0 || idx >= len(params) || params[idx] == "" {
		return def
	}
	v, err := strconv.ParseFloat(params[idx], 64)
	if err != nil {
		return def
	}
	return v
}

func paramInt(params []string, idx int, def int) int {
	if idx < 0 || idx >= len(params) || params[idx] == "" {
		return def
	}
	v, err := strconv.Atoi(params[idx])
	if err != nil {
		return def
	}
	return v
}
