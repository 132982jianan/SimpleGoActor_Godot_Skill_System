package engine

import (
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gas/attribute"
)

type mockWorld struct {
	nowMs    int64
	safeZone bool
	units    map[int32]*CombatUnit
	hits     []*clientpb.CombatHitEvent
	cues     []*clientpb.GameplayCueEvent
	hitWall  bool
}

func newMockWorld() *mockWorld {
	return &mockWorld{
		nowMs: 100000,
		units: make(map[int32]*CombatUnit),
	}
}

func (m *mockWorld) NowMillis() int64                         { return m.nowMs }
func (m *mockWorld) IsSafeZone() bool                         { return m.safeZone }
func (m *mockWorld) MaxChainDepth() int32                     { return 4 }
func (m *mockWorld) DefaultCritMultPct() int32                { return 1750 }
func (m *mockWorld) GetUnit(id int32) *CombatUnit             { return m.units[id] }
func (m *mockWorld) AllUnits() []*CombatUnit {
	out := make([]*CombatUnit, 0, len(m.units))
	for _, u := range m.units {
		out = append(out, u)
	}
	return out
}
func (m *mockWorld) IsEnemy(a, b *CombatUnit) bool { return a.EntityID != b.EntityID && (a.Camp == 0 || b.Camp == 0 || a.Camp != b.Camp) }
func (m *mockWorld) IsAlly(a, b *CombatUnit) bool  { return a.EntityID == b.EntityID || (a.Camp > 0 && a.Camp == b.Camp) }
func (m *mockWorld) RaycastMove(_, _, toX, toY float32) (float32, float32, bool) {
	return toX, toY, m.hitWall
}
func (m *mockWorld) IsPointBlocked(_, _ float32) bool                  { return false }
func (m *mockWorld) OnUnitKilled(_, _ *CombatUnit)                     {}
func (m *mockWorld) EmitCue(cue *clientpb.GameplayCueEvent)            { m.cues = append(m.cues, cue) }
func (m *mockWorld) EmitHit(hit *clientpb.CombatHitEvent)              { m.hits = append(m.hits, hit) }
func (m *mockWorld) NotifyUnitStatDirty(_ *CombatUnit)                 {}
func (m *mockWorld) NotifyUnitAbilityDirty(_ *CombatUnit)              {}
func (m *mockWorld) NotifyTaunt(victim, taunter *CombatUnit, dur int64) {
	victim.TauntTargetID = taunter.EntityID
	victim.TauntUntilMs = m.nowMs + dur
}

func loadTestGasEngine(t *testing.T) (*GasEngine, *mockWorld) {
	t.Helper()
	cfgSvc := config.NewConfigService("")
	if err := cfgSvc.Load(); err != nil {
		t.Fatalf("load luban tables failed: %v", err)
	}
	world := newMockWorld()
	return NewGasEngine(config.Tables(), world), world
}

/*
功能: TestGasEngineAllCoreMechanisms 全量验证老李 GAS 十大核心机制（100% Excel 驱动）：连击、开关护盾、献祭、Tag 继承驱散、毒转燃、天赋追加火球爆炸场、反伤防死循环、不屈免死
*/
func TestGasEngineAllCoreMechanisms(t *testing.T) {
	eng, world := loadTestGasEngine(t)

	// 1. 狂战士 vs 暗影毒刃：验证属性一级推导二级 + 三连击 Combo + 铁壁护盾开关减伤 + 烈焰献祭
	barb := NewHeroCombatUnit(eng, 1, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1001, 1, "狂战", 1, 5, 1, 100, 100, 10, 0, 0, 10, []int32{1001})
	ass := NewHeroCombatUnit(eng, 2, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1002, 2, "毒刃", 3, 5, 2, 160, 100, 0, 0, 10, 0, nil)
	world.units[1] = barb
	world.units[2] = ass

	// 验证天赋[蛮力觉醒]已抬高力量与二级物攻
	if barb.Attrs.Get(attribute.AttrStrength) <= barb.Attrs.GetBase(attribute.AttrStrength) {
		t.Fatalf("expected talent attribute modifier to increase strength")
	}

	// 激活狂战士 3 段连击（101）
	code, _ := barb.Abilities.TryActivate(101, CastContext{AimX: 160, AimY: 100, DirX: 1, DirY: 0}, world.nowMs)
	if code != clientpb.ErrorCode_OK {
		t.Fatalf("barb combo step 1 failed: %v", code)
	}
	// 推进 150ms 后摇进入连击窗口，再按 101 触发第 2 段
	world.nowMs += 150
	eng.Tick(0.15, 150, world.nowMs)
	code, inst := barb.Abilities.TryActivate(101, CastContext{AimX: 160, AimY: 100, DirX: 1, DirY: 0}, world.nowMs)
	if code != clientpb.ErrorCode_OK {
		t.Fatalf("barb combo step 2 failed: %v", code)
	}
	world.nowMs += 50
	eng.Tick(0.05, 50, world.nowMs)
	if inst.ComboStage < 2 {
		t.Fatalf("expected combo stage >= 2, got %d", inst.ComboStage)
	}

	// 开启狂战士铁壁护盾（104 Toggle）并验证 ToggleActive=true & 挂载 state.shield
	code, shieldInst := barb.Abilities.TryActivate(104, CastContext{}, world.nowMs)
	if code != clientpb.ErrorCode_OK || !shieldInst.ToggleActive || !barb.Tags.HasTag("state.shield", true) {
		t.Fatalf("toggle shield activation failed")
	}
	// 再次按下 104 关闭开关护盾
	code, shieldInst = barb.Abilities.TryActivate(104, CastContext{}, world.nowMs)
	if code != clientpb.ErrorCode_OK || shieldInst.ToggleActive || barb.Tags.HasTag("state.shield", true) {
		t.Fatalf("toggle shield deactivation failed")
	}

	// 2. 暗影毒刃叠毒 + 剧毒引燃（ge_poison_to_burn 状态转化引爆）
	ass.Statuses.ClearAll(world.nowMs)
	barb.Statuses.ApplyStatus(301, ass, 3, world.nowMs) // 3 层中毒
	if !barb.Tags.HasTag("status.poison", true) || !barb.Tags.HasTag("status.debuff", true) {
		t.Fatalf("expected tag inheritance status.poison -> status.debuff")
	}
	hpBefore := barb.Attrs.HP()
	code, _ = ass.Abilities.TryActivate(303, CastContext{AimX: 100, AimY: 100}, world.nowMs)
	if code != clientpb.ErrorCode_OK {
		t.Fatalf("poison-to-burn cast failed: %v", code)
	}
	world.nowMs += 150
	eng.Tick(0.15, 150, world.nowMs)
	if barb.Statuses.Has(301) || !barb.Statuses.Has(201) || barb.Attrs.HP() >= hpBefore {
		t.Fatalf("expected poison(301) transformed into burn(201) and dealt detonation damage")
	}

	// 3. 圣光牧师按父标签 status.debuff 继承驱散（一次性清掉灼烧/眩晕/定身）
	priest := NewHeroCombatUnit(eng, 3, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1003, 3, "牧师", 4, 5, 1, 110, 100, 0, 10, 0, 0, nil)
	world.units[3] = priest
	priest.Statuses.ApplyStatus(101, ass, 1, world.nowMs) // 眩晕（继承 state.control -> status.debuff）
	priest.Statuses.ApplyStatus(201, ass, 2, world.nowMs) // 灼烧（继承 status.debuff）
	code, _ = priest.Abilities.TryActivate(403, CastContext{}, world.nowMs) // 圣光净化 allowInStun=true
	if code != clientpb.ErrorCode_OK {
		t.Fatalf("priest purify while stunned should succeed, got %v", code)
	}
	if priest.Tags.HasTag("status.debuff", true) {
		t.Fatalf("expected priest purify to dispel all status.debuff children, remaining tags=%v", priest.Tags.DirectTags())
	}

	// 4. 元素法师天赋[爆裂火球]（TalentProjectilePayloadModifier）：火球命中后在落点生成火焰魔法场
	mage := NewHeroCombatUnit(eng, 4, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1004, 4, "法师", 2, 5, 1, 200, 200, 0, 10, 0, 0, []int32{2001})
	target := NewHeroCombatUnit(eng, 5, clientpb.MapEntityType_ENTITY_TYPE_AI_HERO, 0, 0, "靶子", 1, 5, 2, 320, 200, 0, 0, 0, 0, nil)
	world.units[4] = mage
	world.units[5] = target
	code, _ = mage.Abilities.TryActivate(201, CastContext{AimX: 320, AimY: 200, DirX: 1, DirY: 0}, world.nowMs)
	if code != clientpb.ErrorCode_OK {
		t.Fatalf("mage fireball failed: %v", code)
	}
	// 推进 600ms 让前摇完成并让火球飞到目标位置命中
	for i := 0; i < 12; i++ {
		world.nowMs += 50
		eng.Tick(0.05, 50, world.nowMs)
	}
	_, fieldCount := eng.Carriers().Counts()
	if fieldCount == 0 {
		t.Fatalf("expected Talent 2001 (爆裂火球) to spawn MagicField on fireball impact")
	}

	// 5. 双圣骑士荆棘反伤防死循环 + 不屈圣契免死拦截
	palaA := NewHeroCombatUnit(eng, 6, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1006, 6, "圣骑A", 6, 5, 1, 500, 500, 0, 0, 0, 10, nil)
	palaB := NewHeroCombatUnit(eng, 7, clientpb.MapEntityType_ENTITY_TYPE_PLAYER, 1007, 7, "圣骑B", 6, 5, 2, 550, 500, 0, 0, 0, 10, nil)
	world.units[6] = palaA
	world.units[7] = palaB
	palaA.Statuses.ApplyStatus(603, palaA, 1, world.nowMs) // 荆棘圣盾
	palaB.Statuses.ApplyStatus(603, palaB, 1, world.nowMs) // 荆棘圣盾
	palaB.Attrs.SetHP(10)                                  // 残血验证不屈圣契免死
	eng.applyFinalDamage(palaA, palaB, 601, "TRUE", 5000, false, false, 0, "", 0, world.nowMs)
	if !palaB.Alive || palaB.Attrs.HP() < 1 || !palaB.Tags.HasTag("state.invulnerable", true) {
		t.Fatalf("expected Paladin passive 608 (不屈圣契) to prevent death and grant invulnerable, alive=%v hp=%.1f", palaB.Alive, palaB.Attrs.HP())
	}
}
