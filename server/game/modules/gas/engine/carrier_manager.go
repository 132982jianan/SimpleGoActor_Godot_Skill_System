package engine

import (
	"math"
	"math/rand/v2"
	"sort"

	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
)

/*
GAS 投射物载具实例（对标老李 ProjectileBase：载具-弹头分离、直线/追踪、穿透、链式撞击与天赋额外弹头）
*/
type ProjectileEntity struct {
	InstanceID       int32                 //场景内唯一投射物 ID
	Config           *xls.ProjectileConfig //Luban 静态配置
	SourceAbilityID  int32                 //发射该投射物的技能 ID
	OwnerEntityID    int32                 //发射者实体 ID
	X                float32               //当前坐标 X
	Y                float32               //当前坐标 Y
	VX               float32               //当前速度 X
	VY               float32               //当前速度 Y
	ExpireAtMs       int64                 //超时销毁时间戳
	PierceCount      int32                 //已穿透人数
	HitEntitySet     map[int32]bool        //已命中实体集合（防止同一帧/穿透重复命中）
	ExtraEffectIDs   []int32               //天赋修饰器追加的命中效果（如爆裂火球生成火海）
	ExtraStatuses    []ExtraPayloadStatus  //天赋修饰器追加的弹头状态
}

/*
GAS 魔法场/陷阱载具实例（对标老李 MagicFieldBase：进出型/周期型/陷阱触发型 + ALL/RANDOM/NEAREST 目标选择）
*/
type MagicFieldEntity struct {
	InstanceID     int32                 //场景内唯一魔法场 ID
	Config         *xls.MagicFieldConfig //Luban 静态配置
	OwnerEntityID  int32                 //施法者实体 ID
	Camp           int32                 //施法者阵营
	X              float32               //中心坐标 X
	Y              float32               //中心坐标 Y
	ArmedAtMs      int64                 //陷阱预热完毕时间戳
	ExpireAtMs     int64                 //到期时间戳
	PeriodicAccMs  int64                 //周期触发累计毫秒
	InAreaUnits    map[int32]bool        //ENTER_EXIT 模式下当前位于区域内的实体 ID 集合
}

/*
场景载具管理器（集中驱动全部 ProjectileEntity 与 MagicFieldEntity 并收集每帧增量推送）
*/
type CarrierManager struct {
	engine           *GasEngine                  //所属 GAS 引擎
	nextInstanceID   int32                       //单场景递增载具 ID
	projectiles      map[int32]*ProjectileEntity //活跃投射物表
	fields           map[int32]*MagicFieldEntity //活跃魔法场/陷阱表

	spawnedProj      []*clientpb.MapProjectileInfo //本帧新增投射物
	updatedProj      []*clientpb.MapProjectileInfo //本帧转向更新的追踪投射物
	destroyedProjIDs []int32                       //本帧销毁投射物 ID
	spawnedFields    []*clientpb.MapMagicFieldInfo //本帧新增魔法场
	triggeredFields  []int32                       //本帧触发闪烁的魔法场 ID
	destroyedFields  []int32                       //本帧销毁的魔法场 ID
}

/*
功能: NewCarrierManager 创建场景载具管理器
*/
func NewCarrierManager(engine *GasEngine) *CarrierManager {
	return &CarrierManager{
		engine:      engine,
		projectiles: make(map[int32]*ProjectileEntity, 16),
		fields:      make(map[int32]*MagicFieldEntity, 16),
	}
}

/*
功能: SpawnProjectile 生成投射物载具并自动挂载来自天赋的追加弹头
*/
func (cm *CarrierManager) SpawnProjectile(owner *CombatUnit, abilityID int32, projCfgID int32, dirX, dirY float32, nowMs int64) *ProjectileEntity {
	cfg := cm.engine.Tables().TbProjectileConfig.Get(projCfgID)
	if cfg == nil || owner == nil {
		return nil
	}
	d := float32(math.Hypot(float64(dirX), float64(dirY)))
	if d < 0.001 {
		dirX, dirY, d = 1, 0, 1
	}
	vx := (dirX / d) * float32(cfg.Speed)
	vy := (dirY / d) * float32(cfg.Speed)

	cm.nextInstanceID++
	proj := &ProjectileEntity{
		InstanceID:      cm.nextInstanceID,
		Config:          cfg,
		SourceAbilityID: abilityID,
		OwnerEntityID:   owner.EntityID,
		X:               owner.X + (dirX/d)*26,
		Y:               owner.Y + (dirY/d)*26,
		VX:              vx,
		VY:              vy,
		ExpireAtMs:      nowMs + int64(cfg.MaxLifetimeMs),
		HitEntitySet:    make(map[int32]bool, 4),
	}
	if owner.Talents != nil {
		proj.ExtraEffectIDs = owner.Talents.ExtraProjectileEffects(abilityID)
		proj.ExtraStatuses = owner.Talents.ExtraProjectileStatuses(abilityID)
	}
	cm.projectiles[proj.InstanceID] = proj
	cm.spawnedProj = append(cm.spawnedProj, proj.ToProto())
	return proj
}

/*
功能: SpawnMagicField 生成魔法场/陷阱载具（若超过单施法者上限 maxActivePerCaster 自动顶掉最早生成的场）
*/
func (cm *CarrierManager) SpawnMagicField(owner *CombatUnit, fieldCfgID int32, x, y float32, nowMs int64) *MagicFieldEntity {
	cfg := cm.engine.Tables().TbMagicFieldConfig.Get(fieldCfgID)
	if cfg == nil || owner == nil {
		return nil
	}
	if cfg.MaxActivePerCaster > 0 {
		var owned []*MagicFieldEntity
		for _, f := range cm.fields {
			if f.OwnerEntityID == owner.EntityID && f.Config.Id == cfg.Id {
				owned = append(owned, f)
			}
		}
		if len(owned) >= int(cfg.MaxActivePerCaster) {
			sort.Slice(owned, func(i, j int) bool { return owned[i].InstanceID < owned[j].InstanceID })
			cm.destroyField(owned[0], nowMs)
		}
	}

	cm.nextInstanceID++
	field := &MagicFieldEntity{
		InstanceID:    cm.nextInstanceID,
		Config:        cfg,
		OwnerEntityID: owner.EntityID,
		Camp:          owner.Camp,
		X:             x,
		Y:             y,
		ArmedAtMs:     nowMs + int64(cfg.ArmDelayMs),
		ExpireAtMs:    nowMs + int64(cfg.DurationMs),
		InAreaUnits:   make(map[int32]bool, 4),
	}
	cm.fields[field.InstanceID] = field
	cm.spawnedFields = append(cm.spawnedFields, field.ToProto(nowMs))
	return field
}

/*
功能: Tick 推进全部投射物飞行碰撞与魔法场/陷阱触发（20Hz 串行无锁）
*/
func (cm *CarrierManager) Tick(dtSec float64, dtMs int64, nowMs int64) {
	cm.tickProjectiles(dtSec, nowMs)
	cm.tickMagicFields(dtMs, nowMs)
}

func (cm *CarrierManager) tickProjectiles(dtSec float64, nowMs int64) {
	if len(cm.projectiles) == 0 {
		return
	}
	toDestroy := make([]int32, 0, 4)
	for id, p := range cm.projectiles {
		if nowMs >= p.ExpireAtMs {
			toDestroy = append(toDestroy, id)
			continue
		}
		owner := cm.engine.World().GetUnit(p.OwnerEntityID)
		if owner == nil {
			toDestroy = append(toDestroy, id)
			continue
		}

		// 1. 追踪运动策略（HomingMovementStrategy：自动锁定附近最近敌人转向）
		if p.Config.MovementStrategy == "HOMING" {
			target := cm.findNearestHomingTarget(owner, p.X, p.Y, 460, p.Config.TargetFaction)
			if target != nil {
				dx := float64(target.X - p.X)
				dy := float64(target.Y - p.Y)
				desiredAngle := math.Atan2(dy, dx)
				curAngle := math.Atan2(float64(p.VY), float64(p.VX))
				diff := normalizeAngle(desiredAngle - curAngle)
				maxTurn := float64(p.Config.HomingTurnRate) * dtSec
				if math.Abs(diff) > maxTurn {
					if diff > 0 {
						diff = maxTurn
					} else {
						diff = -maxTurn
					}
				}
				nextAngle := curAngle + diff
				spd := float64(p.Config.Speed)
				p.VX = float32(math.Cos(nextAngle) * spd)
				p.VY = float32(math.Sin(nextAngle) * spd)
			}
		}

		// 2. 步进位移与墙体碰撞检测
		nextX := p.X + p.VX*float32(dtSec)
		nextY := p.Y + p.VY*float32(dtSec)
		if cm.engine.World().IsPointBlocked(nextX, nextY) {
			toDestroy = append(toDestroy, id)
			continue
		}
		p.X = nextX
		p.Y = nextY
		if p.Config.MovementStrategy == "HOMING" {
			cm.updatedProj = append(cm.updatedProj, p.ToProto())
		}

		// 3. 实体碰撞检测与弹头传递
		consumed := false
		for _, unit := range cm.engine.World().AllUnits() {
			if !unit.Alive || unit.EntityID == owner.EntityID || p.HitEntitySet[unit.EntityID] {
				continue
			}
			if !cm.engine.matchFaction(owner, unit, p.Config.TargetFaction) {
				continue
			}
			hitDist := float32(p.Config.Radius) + unit.Radius
			if unit.DistanceToPoint(p.X, p.Y) > hitDist {
				continue
			}
			p.HitEntitySet[unit.EntityID] = true
			if p.Config.ImpactStrategy == "CHAIN" {
				cm.deliverChainImpact(owner, p, unit, nowMs)
				consumed = true
				break
			}
			cm.deliverPayload(owner, p, unit, 1.0, nowMs)
			if p.Config.Piercing && (p.Config.MaxPierceCount < 0 || p.PierceCount < p.Config.MaxPierceCount) {
				p.PierceCount++
			} else {
				consumed = true
				break
			}
		}
		if consumed {
			toDestroy = append(toDestroy, id)
		}
	}

	for _, id := range toDestroy {
		delete(cm.projectiles, id)
		cm.destroyedProjIDs = append(cm.destroyedProjIDs, id)
	}
}

/*
功能: deliverPayload 将投射物携带的弹头（Status + Effect + 天赋追加弹头）传递给命中目标
*/
func (cm *CarrierManager) deliverPayload(owner *CombatUnit, p *ProjectileEntity, target *CombatUnit, damageScale float64, nowMs int64) {
	ctx := &EffectContext{
		Engine:      cm.engine,
		Caster:      owner,
		Target:      target,
		AbilityID:   p.SourceAbilityID,
		AimX:        p.X,
		AimY:        p.Y,
		DamageScale: damageScale,
		NowMs:       nowMs,
	}
	for _, effID := range p.Config.PayloadEffectIds {
		cm.engine.ExecuteEffect(effID, ctx)
	}
	for _, stID := range p.Config.PayloadStatusIds {
		if cm.engine.matchFaction(owner, target, p.Config.TargetFaction) {
			target.Statuses.ApplyStatus(stID, owner, 1, nowMs)
		}
	}
	// 执行天赋追加弹头（如元素法师[爆裂火球]命中时在落点生成火焰魔法场！）
	for _, extraEffID := range p.ExtraEffectIDs {
		cm.engine.ExecuteEffect(extraEffID, &EffectContext{
			Engine:    cm.engine,
			Caster:    owner,
			Target:    owner,
			AbilityID: p.SourceAbilityID,
			AimX:      target.X,
			AimY:      target.Y,
			NowMs:     nowMs,
		})
	}
	for _, extraSt := range p.ExtraStatuses {
		target.Statuses.ApplyStatus(extraSt.StatusID, owner, extraSt.Stacks, nowMs)
	}
}

/*
功能: deliverChainImpact 执行链式弹射撞击策略（对标老李 ProjectileImpactStrategy，如游侠弹射箭最多弹射 4 次）
*/
func (cm *CarrierManager) deliverChainImpact(owner *CombatUnit, p *ProjectileEntity, firstTarget *CombatUnit, nowMs int64) {
	maxBounces := int(p.Config.ChainMaxBounces)
	if maxBounces <= 0 {
		maxBounces = 1
	}
	bounceRadius := float32(p.Config.ChainRadius)
	if bounceRadius <= 0 {
		bounceRadius = 240
	}
	decay := float64(p.Config.ChainDecayPct) / 1000.0

	visited := map[int32]bool{firstTarget.EntityID: true}
	chainPoints := make([]float32, 0, (maxBounces+1)*2)
	chainPoints = append(chainPoints, p.X, p.Y, firstTarget.X, firstTarget.Y)

	curr := firstTarget
	scale := 1.0
	cm.deliverPayload(owner, p, curr, scale, nowMs)

	for bounce := 1; bounce < maxBounces; bounce++ {
		scale *= math.Max(0.25, 1.0-decay)
		var nextTarget *CombatUnit
		bestDist := bounceRadius
		for _, u := range cm.engine.World().AllUnits() {
			if !u.Alive || visited[u.EntityID] || !cm.engine.matchFaction(owner, u, p.Config.TargetFaction) {
				continue
			}
			d := curr.DistanceTo(u)
			if d <= bestDist {
				bestDist = d
				nextTarget = u
			}
		}
		if nextTarget == nil {
			break
		}
		visited[nextTarget.EntityID] = true
		chainPoints = append(chainPoints, nextTarget.X, nextTarget.Y)
		cm.deliverPayload(owner, p, nextTarget, scale, nowMs)
		curr = nextTarget
	}

	cm.engine.World().EmitCue(&clientpb.GameplayCueEvent{
		CueId:          "cue_chain_lightning",
		SourceEntityId: owner.EntityID,
		TargetEntityId: firstTarget.EntityID,
		X:              p.X,
		Y:              p.Y,
		DurationMs:     450,
		ChainPoints:    chainPoints,
	})
}

func (cm *CarrierManager) tickMagicFields(dtMs int64, nowMs int64) {
	if len(cm.fields) == 0 {
		return
	}
	toDestroy := make([]*MagicFieldEntity, 0, 2)
	for _, f := range cm.fields {
		if nowMs >= f.ExpireAtMs {
			toDestroy = append(toDestroy, f)
			continue
		}
		owner := cm.engine.World().GetUnit(f.OwnerEntityID)
		if owner == nil {
			toDestroy = append(toDestroy, f)
			continue
		}

		switch f.Config.TriggerMode {
		case "ENTER_EXIT":
			// 进出即时型（如暗影烟雾阵：进入挂致盲减速，离开立即移除）
			nowIn := make(map[int32]bool)
			candidates := cm.engine.FindTargetsInCircle(owner, f.X, f.Y, float32(f.Config.Radius), f.Config.TargetFaction)
			for _, u := range candidates {
				nowIn[u.EntityID] = true
				if !f.InAreaUnits[u.EntityID] {
					f.InAreaUnits[u.EntityID] = true
					for _, stID := range f.Config.PayloadStatusIds {
						u.Statuses.ApplyStatus(stID, owner, 1, nowMs)
					}
				}
			}
			for prevID := range f.InAreaUnits {
				if !nowIn[prevID] {
					delete(f.InAreaUnits, prevID)
					if u := cm.engine.World().GetUnit(prevID); u != nil {
						for _, stID := range f.Config.PayloadStatusIds {
							u.Statuses.RemoveStatus(stID, false, nowMs)
						}
					}
				}
			}

		case "TRAP":
			// 陷阱触发型（如游侠冰霜陷阱：预热完成后有敌人踏入即刻引爆并销毁）
			if nowMs < f.ArmedAtMs {
				continue
			}
			triggerUnits := cm.engine.FindTargetsInCircle(owner, f.X, f.Y, float32(f.Config.Radius), f.Config.TargetFaction)
			if len(triggerUnits) > 0 {
				boomTargets := cm.engine.FindTargetsInCircle(owner, f.X, f.Y, float32(f.Config.Radius)*2.1, f.Config.TargetFaction)
				cm.applyFieldPayload(owner, f, boomTargets, nowMs)
				cm.triggeredFields = append(cm.triggeredFields, f.InstanceID)
				toDestroy = append(toDestroy, f)
			}

		default: // PERIODIC
			interval := int64(f.Config.PeriodicIntervalMs)
			if interval <= 0 {
				interval = 500
			}
			f.PeriodicAccMs += dtMs
			if f.PeriodicAccMs >= interval {
				f.PeriodicAccMs -= interval
				selected := cm.selectFieldTargets(owner, f)
				if len(selected) > 0 {
					cm.applyFieldPayload(owner, f, selected, nowMs)
					cm.triggeredFields = append(cm.triggeredFields, f.InstanceID)
				}
			}
		}
	}

	for _, f := range toDestroy {
		cm.destroyField(f, nowMs)
	}
}

/*
功能: selectFieldTargets 按 ALL / RANDOM / NEAREST 策略筛选魔法场作用目标（对标老李 MagicFieldBase）
*/
func (cm *CarrierManager) selectFieldTargets(owner *CombatUnit, f *MagicFieldEntity) []*CombatUnit {
	all := cm.engine.FindTargetsInCircle(owner, f.X, f.Y, float32(f.Config.Radius), f.Config.TargetFaction)
	maxCount := int(f.Config.TargetCount)
	if maxCount <= 0 || len(all) <= maxCount || f.Config.TargetSelectionMode == "ALL" {
		return all
	}
	switch f.Config.TargetSelectionMode {
	case "NEAREST":
		sort.Slice(all, func(i, j int) bool {
			return all[i].DistanceToPoint(f.X, f.Y) < all[j].DistanceToPoint(f.X, f.Y)
		})
		return all[:maxCount]
	case "RANDOM":
		rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
		return all[:maxCount]
	default:
		return all
	}
}

func (cm *CarrierManager) applyFieldPayload(owner *CombatUnit, f *MagicFieldEntity, targets []*CombatUnit, nowMs int64) {
	for _, t := range targets {
		for _, effID := range f.Config.PayloadEffectIds {
			cm.engine.ExecuteEffect(effID, &EffectContext{
				Engine: cm.engine,
				Caster: owner,
				Target: t,
				AimX:   f.X,
				AimY:   f.Y,
				NowMs:  nowMs,
			})
		}
		for _, stID := range f.Config.PayloadStatusIds {
			t.Statuses.ApplyStatus(stID, owner, 1, nowMs)
		}
	}
}

func (cm *CarrierManager) destroyField(f *MagicFieldEntity, nowMs int64) {
	if _, exists := cm.fields[f.InstanceID]; !exists {
		return
	}
	if f.Config.TriggerMode == "ENTER_EXIT" {
		for unitID := range f.InAreaUnits {
			if u := cm.engine.World().GetUnit(unitID); u != nil {
				for _, stID := range f.Config.PayloadStatusIds {
					u.Statuses.RemoveStatus(stID, false, nowMs)
				}
			}
		}
	}
	delete(cm.fields, f.InstanceID)
	cm.destroyedFields = append(cm.destroyedFields, f.InstanceID)
}

func (cm *CarrierManager) findNearestHomingTarget(owner *CombatUnit, x, y, maxDist float32, faction string) *CombatUnit {
	var best *CombatUnit
	bestD := maxDist
	for _, u := range cm.engine.World().AllUnits() {
		if !u.Alive || u.EntityID == owner.EntityID || !cm.engine.matchFaction(owner, u, faction) {
			continue
		}
		d := u.DistanceToPoint(x, y)
		if d < bestD {
			bestD = d
			best = u
		}
	}
	return best
}

/*
功能: DrainProjectilePush 取出本帧投射物增/改/删增量包
*/
func (cm *CarrierManager) DrainProjectilePush() *clientpb.MapProjectilePush {
	if len(cm.spawnedProj) == 0 && len(cm.updatedProj) == 0 && len(cm.destroyedProjIDs) == 0 {
		return nil
	}
	push := &clientpb.MapProjectilePush{
		Spawned:      cm.spawnedProj,
		Updated:      cm.updatedProj,
		DestroyedIds: cm.destroyedProjIDs,
	}
	cm.spawnedProj = nil
	cm.updatedProj = nil
	cm.destroyedProjIDs = nil
	return push
}

/*
功能: DrainMagicFieldPush 取出本帧魔法场增/触发/删增量包
*/
func (cm *CarrierManager) DrainMagicFieldPush() *clientpb.MapMagicFieldPush {
	if len(cm.spawnedFields) == 0 && len(cm.triggeredFields) == 0 && len(cm.destroyedFields) == 0 {
		return nil
	}
	push := &clientpb.MapMagicFieldPush{
		Spawned:      cm.spawnedFields,
		TriggeredIds: cm.triggeredFields,
		DestroyedIds: cm.destroyedFields,
	}
	cm.spawnedFields = nil
	cm.triggeredFields = nil
	cm.destroyedFields = nil
	return push
}

/*
功能: AllProjectileProtos 返回全部活跃投射物快照（进图同步用）
*/
func (cm *CarrierManager) AllProjectileProtos() []*clientpb.MapProjectileInfo {
	out := make([]*clientpb.MapProjectileInfo, 0, len(cm.projectiles))
	for _, p := range cm.projectiles {
		out = append(out, p.ToProto())
	}
	return out
}

/*
功能: AllMagicFieldProtos 返回全部活跃魔法场快照（进图同步用）
*/
func (cm *CarrierManager) AllMagicFieldProtos(nowMs int64) []*clientpb.MapMagicFieldInfo {
	out := make([]*clientpb.MapMagicFieldInfo, 0, len(cm.fields))
	for _, f := range cm.fields {
		out = append(out, f.ToProto(nowMs))
	}
	return out
}

/*
功能: Counts 返回当前活跃投射物与魔法场总数（供 Insight 运维监控）
*/
func (cm *CarrierManager) Counts() (int32, int32) {
	return int32(len(cm.projectiles)), int32(len(cm.fields))
}

/*
功能: ToProto 导出单个投射物快照
*/
func (p *ProjectileEntity) ToProto() *clientpb.MapProjectileInfo {
	return &clientpb.MapProjectileInfo{
		ProjectileInstanceId: p.InstanceID,
		ConfigId:             p.Config.Id,
		OwnerEntityId:        p.OwnerEntityID,
		X:                    p.X,
		Y:                    p.Y,
		Vx:                   p.VX,
		Vy:                   p.VY,
		Radius:               float32(p.Config.Radius),
		CueId:                p.Config.CueId,
	}
}

/*
功能: ToProto 导出单个魔法场快照
*/
func (f *MagicFieldEntity) ToProto(nowMs int64) *clientpb.MapMagicFieldInfo {
	return &clientpb.MapMagicFieldInfo{
		FieldInstanceId: f.InstanceID,
		ConfigId:        f.Config.Id,
		OwnerEntityId:   f.OwnerEntityID,
		Camp:            f.Camp,
		X:               f.X,
		Y:               f.Y,
		Radius:          float32(f.Config.Radius),
		TriggerMode:     f.Config.TriggerMode,
		Armed:           nowMs >= f.ArmedAtMs,
		ExpireAtMs:      f.ExpireAtMs,
		DurationMs:      f.Config.DurationMs,
		CueId:           f.Config.CueId,
	}
}

func normalizeAngle(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a < -math.Pi {
		a += 2 * math.Pi
	}
	return a
}
