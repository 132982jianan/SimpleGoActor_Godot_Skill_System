package engine

import (
	"math"

	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/eventbus"
	"simplegoactor/server/game/modules/gas/tag"
)

/*
场景级 GAS 技能系统统一引擎门面（归属单个 MapActor 独占持有，单 goroutine 20Hz 无锁运行）
*/
type GasEngine struct {
	tables      *xls.Tables               //Luban 只读策划配置表快照
	world       WorldPort                 //外部地图世界端口
	tagRegistry *tag.TagRegistry          //预构建层级标签关系表
	eventBus    *eventbus.AbilityEventBus //场景同步事件总线
	carriers    *CarrierManager           //投射物与魔法场载具管理器
}

/*
功能: NewGasEngine 为单个 MapActor 初始化完整的老李 GAS 运行时引擎
*/
func NewGasEngine(tables *xls.Tables, world WorldPort) *GasEngine {
	eng := &GasEngine{
		tables:      tables,
		world:       world,
		tagRegistry: tag.NewTagRegistry(tables.TbTagConfig.GetDataList()),
	}
	eng.carriers = NewCarrierManager(eng)
	eng.eventBus = eventbus.NewAbilityEventBus(func(ev *eventbus.GameEvent) {
		if ev == nil || ev.EntityID <= 0 {
			return
		}
		if unit := eng.world.GetUnit(ev.EntityID); unit != nil && unit.Statuses != nil {
			unit.Statuses.HandleEvent(ev, eng.world.NowMillis())
		}
	})
	return eng
}

/*
功能: Tables 返回 Luban 只读配置表集合
*/
func (e *GasEngine) Tables() *xls.Tables {
	return e.tables
}

/*
功能: World 返回地图世界端口
*/
func (e *GasEngine) World() WorldPort {
	return e.world
}

/*
功能: TagRegistry 返回层级标签关系表
*/
func (e *GasEngine) TagRegistry() *tag.TagRegistry {
	return e.tagRegistry
}

/*
功能: EventBus 返回场景内同步事件总线
*/
func (e *GasEngine) EventBus() *eventbus.AbilityEventBus {
	return e.eventBus
}

/*
功能: Carriers 返回投射物与魔法场载具管理器
*/
func (e *GasEngine) Carriers() *CarrierManager {
	return e.carriers
}

/*
功能: Tick 按 50ms 固定步长推进全部实体的回蓝、Status 周期/过期、技能行为树及投射物/魔法场载具
*/
func (e *GasEngine) Tick(dtSec float64, dtMs int64, nowMs int64) {
	for _, u := range e.world.AllUnits() {
		if u.Alive {
			u.Attrs.TickRegen(dtSec)
		}
		u.Statuses.Tick(dtMs, nowMs)
		u.Abilities.Tick(dtSec, nowMs)
	}
	e.carriers.Tick(dtSec, dtMs, nowMs)
}

/*
功能: FindTargetsInCircle 圆形几何选目标（支持阵营过滤）
*/
func (e *GasEngine) FindTargetsInCircle(caster *CombatUnit, cx, cy, radius float32, faction string) []*CombatUnit {
	out := make([]*CombatUnit, 0, 8)
	for _, u := range e.world.AllUnits() {
		if !u.Alive {
			continue
		}
		if !e.matchFaction(caster, u, faction) {
			continue
		}
		if u.DistanceToPoint(cx, cy) <= radius+u.Radius {
			out = append(out, u)
		}
	}
	return out
}

/*
功能: FindTargetsInSector 前方扇形几何选目标（对标老李近战挥砍/震退射击）
*/
func (e *GasEngine) FindTargetsInSector(caster *CombatUnit, radius, angleDeg float32, faction string) []*CombatUnit {
	halfRad := float64(angleDeg) * math.Pi / 360.0
	out := make([]*CombatUnit, 0, 8)
	for _, u := range e.world.AllUnits() {
		if !u.Alive {
			continue
		}
		if !e.matchFaction(caster, u, faction) {
			continue
		}
		d := caster.DistanceTo(u)
		if d > radius+u.Radius {
			continue
		}
		if d < 18 {
			out = append(out, u)
			continue
		}
		dirAngle := math.Atan2(float64(u.Y-caster.Y), float64(u.X-caster.X))
		diff := math.Abs(normalizeAngle(dirAngle - float64(caster.Facing)))
		if diff <= halfRad {
			out = append(out, u)
		}
	}
	return out
}
