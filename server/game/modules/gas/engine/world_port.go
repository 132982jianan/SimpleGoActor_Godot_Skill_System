package engine

import "simplegoactor/server/common/proto/clientpb"

/*
GAS 技能引擎访问外部地图世界能力的只读/受控端口接口（由 MapWorldEngine 与单测 MockWorld 实现）
*/
type WorldPort interface {
	NowMillis() int64
	IsSafeZone() bool
	MaxChainDepth() int32
	DefaultCritMultPct() int32
	GetUnit(entityID int32) *CombatUnit
	AllUnits() []*CombatUnit
	IsEnemy(a *CombatUnit, b *CombatUnit) bool
	IsAlly(a *CombatUnit, b *CombatUnit) bool
	RaycastMove(fromX, fromY, toX, toY float32) (finalX float32, finalY float32, hitWall bool)
	IsPointBlocked(x, y float32) bool
	OnUnitKilled(killer *CombatUnit, victim *CombatUnit)
	EmitCue(cue *clientpb.GameplayCueEvent)
	EmitHit(hit *clientpb.CombatHitEvent)
	NotifyUnitStatDirty(unit *CombatUnit)
	NotifyUnitAbilityDirty(unit *CombatUnit)
	NotifyTaunt(victim *CombatUnit, taunter *CombatUnit, durationMs int64)
}
