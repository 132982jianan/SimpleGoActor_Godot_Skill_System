package engine

import (
	"fmt"
	"sort"

	"simplegoactor/server/common/db/mmo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/eventbus"
)

/*
单个运行时 GAS Status 实例（完整支持 Duration / 4 种 Stacking / Priority / Periodic / EventListener）
*/
type StatusInstance struct {
	Config            *xls.StatusConfig //Luban 静态配置
	SourceEntityID    int32             //施加者实体 ID
	SourcePlayerID    int64             //施加者玩家 ID（用于持久化恢复）
	Stacks            int32             //当前叠加层数
	DurationMs        int64             //总时长（-1 永久）
	ExpireAtMs        int64             //逻辑到期时间戳（<=0 表示永久）
	PeriodicElapsedMs int64             //周期效果累计毫秒
	LastEventFireMs   int64             //事件监听上次触发时间戳（用于内置 CD）
	SourceKey         string            //Modifier 回滚源标识（"status:<id>"）
}

/*
单实体 GAS 状态组件（对标老李 GameplayStatusComponent，零互斥锁）
*/
type StatusComponent struct {
	engine          *GasEngine                //所属 GAS 引擎
	owner           *CombatUnit               //宿主战斗实体
	id2InstanceMap  map[int32]*StatusInstance //statusId -> 激活实例
	dirty           bool                      //是否发生状态变更需同步客户端
}

/*
功能: NewStatusComponent 创建实体状态管理组件
*/
func NewStatusComponent(engine *GasEngine, owner *CombatUnit) *StatusComponent {
	return &StatusComponent{
		engine:         engine,
		owner:          owner,
		id2InstanceMap: make(map[int32]*StatusInstance, 8),
	}
}

/*
功能: ApplyStatus 施加状态（处理免疫校验、Priority 优先级、4 种叠加策略、Tag 挂载与 ApplyEffects）
*/
func (sc *StatusComponent) ApplyStatus(statusID int32, instigator *CombatUnit, stacks int32, nowMs int64) *StatusInstance {
	cfg := sc.engine.Tables().TbStatusConfig.Get(statusID)
	if cfg == nil {
		return nil
	}
	if stacks <= 0 {
		stacks = 1
	}

	// 1. 免疫与互斥拦截：无敌状态拦截一切 DEBUFF/CONTROL；霸体拦截 CONTROL
	if cfg.Category == "DEBUFF" || cfg.Category == "CONTROL" {
		if sc.owner.Tags.HasTag("state.invulnerable", true) {
			return nil
		}
	}
	if cfg.Category == "CONTROL" {
		if sc.owner.Tags.HasTag("state.super_armor", true) {
			return nil
		}
	}

	// 2. 已有同 ID 状态处理：遵循 4 种 StackingPolicy（REFRESH_DURATION / INTENSITY / ACCUMULATE_DURATION / REFRESH_AND_STACK）
	if existing, exists := sc.id2InstanceMap[statusID]; exists && existing != nil {
		if cfg.Priority < existing.Config.Priority {
			return existing
		}
		if instigator != nil {
			existing.SourceEntityID = instigator.EntityID
			existing.SourcePlayerID = instigator.PlayerID
		}
		oldStacks := existing.Stacks
		maxStacks := cfg.MaxStacks
		if maxStacks <= 0 {
			maxStacks = 1
		}

		switch cfg.StackingPolicy {
		case "INTENSITY":
			next := existing.Stacks + stacks
			if next > maxStacks {
				next = maxStacks
			}
			existing.Stacks = next
		case "ACCUMULATE_DURATION":
			if cfg.DurationMs > 0 {
				if existing.ExpireAtMs <= nowMs {
					existing.ExpireAtMs = nowMs + int64(cfg.DurationMs)
				} else {
					existing.ExpireAtMs += int64(cfg.DurationMs)
				}
				existing.DurationMs = existing.ExpireAtMs - nowMs
			}
		case "REFRESH_AND_STACK":
			next := existing.Stacks + stacks
			if next > maxStacks {
				next = maxStacks
			}
			existing.Stacks = next
			if cfg.DurationMs > 0 {
				existing.DurationMs = int64(cfg.DurationMs)
				existing.ExpireAtMs = nowMs + int64(cfg.DurationMs)
			}
		default: // REFRESH_DURATION
			if cfg.DurationMs > 0 {
				existing.DurationMs = int64(cfg.DurationMs)
				existing.ExpireAtMs = nowMs + int64(cfg.DurationMs)
			}
		}

		// 若层数变化且有属性修饰效果，先回滚旧层数再按新层数重算（零漂移）
		if existing.Stacks != oldStacks && len(cfg.ApplyEffectIds) > 0 {
			sc.owner.Attrs.RemoveModifiersBySource(existing.SourceKey)
			sc.applyStatusEffects(existing, cfg.ApplyEffectIds, nowMs)
		}
		sc.dirty = true
		return existing
	}

	// 3. 创建新 StatusInstance 并写入容器
	maxStacks := cfg.MaxStacks
	if maxStacks <= 0 {
		maxStacks = 1
	}
	if stacks > maxStacks {
		stacks = maxStacks
	}
	var srcEntID int32
	var srcPlayerID int64
	if instigator != nil {
		srcEntID = instigator.EntityID
		srcPlayerID = instigator.PlayerID
	}
	durMs := int64(cfg.DurationMs)
	expireAt := int64(0)
	if durMs > 0 {
		expireAt = nowMs + durMs
	}
	inst := &StatusInstance{
		Config:         cfg,
		SourceEntityID: srcEntID,
		SourcePlayerID: srcPlayerID,
		Stacks:         stacks,
		DurationMs:     durMs,
		ExpireAtMs:     expireAt,
		SourceKey:      fmt.Sprintf("status:%d", cfg.Id),
	}
	sc.id2InstanceMap[statusID] = inst

	// 4. 挂载状态自带的全部 Tag（自动处理互斥清除，如无敌自动清除已有控制/负面状态）
	for _, t := range cfg.Tags {
		if t != "" {
			sc.owner.Tags.AddTag(t)
		}
	}
	// 若本状态带互斥标签（如 state.invulnerable / state.super_armor），顺带清理因互斥失去标签的旧状态
	sc.cleanupStatusesWhoseTagsWereExcluded(statusID)

	// 5. 执行 ApplyEffects（如属性修饰、护盾添加等）并下发 Cue 与事件
	if len(cfg.ApplyEffectIds) > 0 {
		sc.applyStatusEffects(inst, cfg.ApplyEffectIds, nowMs)
	}
	if cfg.CueId != "" {
		sc.engine.World().EmitCue(&clientpb.GameplayCueEvent{
			CueId:          cfg.CueId,
			SourceEntityId: srcEntID,
			TargetEntityId: sc.owner.EntityID,
			X:              sc.owner.X,
			Y:              sc.owner.Y,
			DurationMs:     cfg.DurationMs,
		})
	}
	sc.engine.EventBus().Emit(&eventbus.GameEvent{
		Type:          "status_applied",
		EntityID:      sc.owner.EntityID,
		OtherEntityID: srcEntID,
		StatusID:      statusID,
		Detail:        fmt.Sprintf("%s x%d", cfg.Name, stacks),
	})
	sc.dirty = true
	return inst
}

/*
功能: RemoveStatus 移除指定 ID 的激活状态（回滚属性 Modifier、移除护盾与 Tag、执行 RemoveEffects）
*/
func (sc *StatusComponent) RemoveStatus(statusID int32, triggerRemoveEffects bool, nowMs int64) bool {
	inst, exists := sc.id2InstanceMap[statusID]
	if !exists || inst == nil {
		return false
	}
	delete(sc.id2InstanceMap, statusID)

	// 1. 回滚该状态挂载的全部属性修饰器与吸收护盾
	sc.owner.Attrs.RemoveModifiersBySource(inst.SourceKey)
	sc.owner.Attrs.RemoveShieldByStatus(statusID)

	// 2. 移除引用计数 Tag
	for _, t := range inst.Config.Tags {
		if t != "" {
			sc.owner.Tags.RemoveTag(t)
		}
	}

	// 3. 按需执行 RemoveEffects（如圣骑士荆棘圣盾碎裂/结束触发圣光震爆）
	if triggerRemoveEffects && len(inst.Config.RemoveEffectIds) > 0 {
		sc.triggerRemoveEffects(inst, nowMs)
	}

	sc.engine.EventBus().Emit(&eventbus.GameEvent{
		Type:     "status_removed",
		EntityID: sc.owner.EntityID,
		StatusID: statusID,
		Detail:   inst.Config.Name,
	})
	sc.dirty = true
	return true
}

/*
功能: RemoveStatusesByTag 按标签继承树批量驱散状态（如驱散 status.debuff 自动清除 burn/poison/freeze/stun/root）
*/
func (sc *StatusComponent) RemoveStatusesByTag(tagID string, maxCount int32, nowMs int64) int32 {
	if tagID == "" {
		return 0
	}
	reg := sc.engine.TagRegistry()
	toRemove := make([]int32, 0, 4)
	for id, inst := range sc.id2InstanceMap {
		if inst.Config.Category == "PASSIVE" {
			continue
		}
		matched := false
		for _, t := range inst.Config.Tags {
			if reg.InheritsFrom(t, tagID) {
				matched = true
				break
			}
		}
		if matched {
			toRemove = append(toRemove, id)
		}
	}
	sort.Slice(toRemove, func(i, j int) bool { return toRemove[i] < toRemove[j] })
	removed := int32(0)
	for _, id := range toRemove {
		if maxCount > 0 && removed >= maxCount {
			break
		}
		// 驱散移除不触发过期爆炸
		if sc.RemoveStatus(id, false, nowMs) {
			removed++
		}
	}
	return removed
}

/*
功能: ClearOnDeath 实体阵亡时清理所有 deathRemove=true 的状态（保留被动状态）
*/
func (sc *StatusComponent) ClearOnDeath(nowMs int64) {
	ids := make([]int32, 0, len(sc.id2InstanceMap))
	for id, inst := range sc.id2InstanceMap {
		if inst.Config.DeathRemove {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		sc.RemoveStatus(id, false, nowMs)
	}
}

/*
功能: ClearAll 清空全部状态（切英雄时重置使用）
*/
func (sc *StatusComponent) ClearAll(nowMs int64) {
	ids := make([]int32, 0, len(sc.id2InstanceMap))
	for id := range sc.id2InstanceMap {
		ids = append(ids, id)
	}
	for _, id := range ids {
		sc.RemoveStatus(id, false, nowMs)
	}
}

/*
功能: Tick 推进全部状态的周期效果（DoT/HoT/光环脉冲）与自然到期检测
*/
func (sc *StatusComponent) Tick(dtMs int64, nowMs int64) {
	if len(sc.id2InstanceMap) == 0 {
		return
	}
	expiredIDs := make([]int32, 0, 2)
	periodicList := make([]*StatusInstance, 0, 4)

	for id, inst := range sc.id2InstanceMap {
		if inst.ExpireAtMs > 0 && nowMs >= inst.ExpireAtMs {
			expiredIDs = append(expiredIDs, id)
			continue
		}
		if inst.Config.PeriodicIntervalMs > 0 && len(inst.Config.PeriodicEffectIds) > 0 {
			inst.PeriodicElapsedMs += dtMs
			if inst.PeriodicElapsedMs >= int64(inst.Config.PeriodicIntervalMs) {
				inst.PeriodicElapsedMs -= int64(inst.Config.PeriodicIntervalMs)
				periodicList = append(periodicList, inst)
			}
		}
	}

	for _, inst := range periodicList {
		if !sc.owner.Alive {
			break
		}
		sc.applyStatusEffects(inst, inst.Config.PeriodicEffectIds, nowMs)
	}
	for _, id := range expiredIDs {
		sc.RemoveStatus(id, true, nowMs)
	}
}

/*
功能: HandleEvent 分发 GAS 场景同步事件至本实体带 EventListener 的激活状态（如铁壁护盾减伤、荆棘反伤、不屈免死、暴击回蓝）
*/
func (sc *StatusComponent) HandleEvent(ev *eventbus.GameEvent, nowMs int64) {
	if ev == nil || ev.EntityID != sc.owner.EntityID {
		return
	}
	for _, inst := range sc.id2InstanceMap {
		cfg := inst.Config
		if cfg.EventType == "" || len(cfg.EventEffectIds) == 0 {
			continue
		}
		if cfg.EventType != ev.Type {
			continue
		}
		if cfg.EventInternalCdMs > 0 && inst.LastEventFireMs > 0 && nowMs-inst.LastEventFireMs < int64(cfg.EventInternalCdMs) {
			continue
		}
		inst.LastEventFireMs = nowMs

		// 执行事件监听挂载的效果列表
		ctx := &EffectContext{
			Engine:         sc.engine,
			Caster:         sc.owner,
			Target:         sc.owner,
			AimX:           sc.owner.X,
			AimY:           sc.owner.Y,
			NowMs:          nowMs,
			StatusID:       cfg.Id,
			StatusStacks:   inst.Stacks,
			SourceKey:      inst.SourceKey,
			SourceLabel:    cfg.Name,
			ChainDepth:     ev.ChainDepth + 1,
			IncomingEvent:  ev,
		}
		for _, effID := range cfg.EventEffectIds {
			sc.engine.ExecuteEffect(effID, ctx)
		}
		if ev.Type == "before_fatal" && ev.FatalSavedOut != nil {
			*ev.FatalSavedOut = true
		}
	}
}

/*
功能: Get 获取指定 ID 的激活状态实例
*/
func (sc *StatusComponent) Get(statusID int32) *StatusInstance {
	return sc.id2InstanceMap[statusID]
}

/*
功能: Has 判断是否拥有指定状态
*/
func (sc *StatusComponent) Has(statusID int32) bool {
	_, ok := sc.id2InstanceMap[statusID]
	return ok
}

/*
功能: BuildStatusSnapshots 生成下发给客户端的状态列表快照
*/
func (sc *StatusComponent) BuildStatusSnapshots(nowMs int64) []*clientpb.MapStatusInfo {
	if len(sc.id2InstanceMap) == 0 {
		return nil
	}
	ids := make([]int32, 0, len(sc.id2InstanceMap))
	for id := range sc.id2InstanceMap {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	out := make([]*clientpb.MapStatusInfo, 0, len(ids))
	for _, id := range ids {
		inst := sc.id2InstanceMap[id]
		remain := int64(-1)
		if inst.ExpireAtMs > 0 {
			remain = inst.ExpireAtMs - nowMs
			if remain < 0 {
				remain = 0
			}
		}
		out = append(out, &clientpb.MapStatusInfo{
			StatusId:       inst.Config.Id,
			Code:           inst.Config.Code,
			Name:           inst.Config.Name,
			Category:       inst.Config.Category,
			Stacks:         inst.Stacks,
			RemainMs:       remain,
			DurationMs:     inst.DurationMs,
			SourceEntityId: inst.SourceEntityID,
		})
	}
	return out
}

/*
功能: ExportSavedStatuses 导出标记为 isSave=true 的长效状态供切图、跨服传送与离线落库
*/
func (sc *StatusComponent) ExportSavedStatuses(nowMs int64) []mmo.SavedStatus {
	out := make([]mmo.SavedStatus, 0, 4)
	for _, inst := range sc.id2InstanceMap {
		if !inst.Config.IsSave {
			continue
		}
		remain := int64(-1)
		if inst.ExpireAtMs > 0 {
			remain = inst.ExpireAtMs - nowMs
			if remain <= 0 {
				continue
			}
		}
		out = append(out, mmo.SavedStatus{
			StatusID:       inst.Config.Id,
			Stacks:         inst.Stacks,
			RemainMs:       remain,
			ExpireAtMs:     inst.ExpireAtMs,
			SourcePlayerID: inst.SourcePlayerID,
		})
	}
	return out
}

/*
功能: RestoreSavedStatuses 进图或跨服落地后恢复持久化长效状态
*/
func (sc *StatusComponent) RestoreSavedStatuses(saved []mmo.SavedStatus, nowMs int64) {
	for _, item := range saved {
		if item.RemainMs == 0 {
			continue
		}
		inst := sc.ApplyStatus(item.StatusID, sc.owner, item.Stacks, nowMs)
		if inst != nil && item.RemainMs > 0 {
			inst.ExpireAtMs = nowMs + item.RemainMs
		}
	}
}

/*
功能: ConsumeDirty 读取并复位状态变更脏标记
*/
func (sc *StatusComponent) ConsumeDirty() bool {
	if !sc.dirty {
		return false
	}
	sc.dirty = false
	return true
}

/*
功能: applyStatusEffects 执行状态的 Apply 或 Periodic 效果列表
*/
func (sc *StatusComponent) applyStatusEffects(inst *StatusInstance, effectIDs []int32, nowMs int64) {
	caster := sc.engine.World().GetUnit(inst.SourceEntityID)
	if caster == nil {
		caster = sc.owner
	}
	ctx := &EffectContext{
		Engine:       sc.engine,
		Caster:       caster,
		Target:       sc.owner,
		AimX:         sc.owner.X,
		AimY:         sc.owner.Y,
		NowMs:        nowMs,
		StatusID:     inst.Config.Id,
		StatusStacks: inst.Stacks,
		SourceKey:    inst.SourceKey,
		SourceLabel:  inst.Config.Name,
	}
	for _, effID := range effectIDs {
		sc.engine.ExecuteEffect(effID, ctx)
	}
}

/*
功能: triggerRemoveEffects 执行状态结束/护盾碎裂时的 RemoveEffects（若为敌方 AOE 如荆棘震爆则搜索周边敌人）
*/
func (sc *StatusComponent) triggerRemoveEffects(inst *StatusInstance, nowMs int64) {
	for _, effID := range inst.Config.RemoveEffectIds {
		effCfg := sc.engine.Tables().TbEffectConfig.Get(effID)
		if effCfg == nil {
			continue
		}
		if effCfg.TargetFaction == "ENEMY" {
			targets := sc.engine.FindTargetsInCircle(sc.owner, sc.owner.X, sc.owner.Y, 210, "ENEMY")
			for _, t := range targets {
				sc.engine.ExecuteEffect(effID, &EffectContext{
					Engine:       sc.engine,
					Caster:       sc.owner,
					Target:       t,
					AimX:         sc.owner.X,
					AimY:         sc.owner.Y,
					NowMs:        nowMs,
					StatusID:     inst.Config.Id,
					StatusStacks: inst.Stacks,
					SourceKey:    inst.SourceKey,
					SourceLabel:  inst.Config.Name,
				})
			}
			continue
		}
		sc.engine.ExecuteEffect(effID, &EffectContext{
			Engine:       sc.engine,
			Caster:       sc.owner,
			Target:       sc.owner,
			AimX:         sc.owner.X,
			AimY:         sc.owner.Y,
			NowMs:        nowMs,
			StatusID:     inst.Config.Id,
			StatusStacks: inst.Stacks,
			SourceKey:    inst.SourceKey,
			SourceLabel:  inst.Config.Name,
		})
	}
}

/*
功能: cleanupStatusesWhoseTagsWereExcluded 当新状态通过互斥 Tag 清除旧标签时，同步清理对应失效的旧控制/负面状态
*/
func (sc *StatusComponent) cleanupStatusesWhoseTagsWereExcluded(newStatusID int32) {
	stale := make([]int32, 0, 2)
	for id, inst := range sc.id2InstanceMap {
		if id == newStatusID || inst.Config.Category == "PASSIVE" || len(inst.Config.Tags) == 0 {
			continue
		}
		hasAny := false
		for _, t := range inst.Config.Tags {
			if sc.owner.Tags.HasTag(t, false) {
				hasAny = true
				break
			}
		}
		if !hasAny {
			stale = append(stale, id)
		}
	}
	for _, id := range stale {
		delete(sc.id2InstanceMap, id)
		sc.owner.Attrs.RemoveModifiersBySource(fmt.Sprintf("status:%d", id))
		sc.dirty = true
	}
}
