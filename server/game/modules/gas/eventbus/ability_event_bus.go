package eventbus

import "fmt"

/*
GAS 场景内同步事件负载（运行于 MapActor 单 goroutine，驱动 Status 事件监听与调试日志）
*/
type GameEvent struct {
	Type          string  //事件名（ability_activated / damage_incoming / damage_incoming_low_hp / damage_dealt / crit_hit / status_applied / status_removed / entity_killed / before_fatal）
	EntityID      int32   //主实体 ID（如受击者或施法者）
	OtherEntityID int32   //关联实体 ID（如攻击者或目标）
	AbilityID     int32   //相关技能 ID
	StatusID      int32   //相关状态 ID
	DamageValue   float64 //伤害数值（damage_incoming 时允许监听器通过指针修改减伤/反伤）
	ModifiedDmg   *float64//指向当前可修改伤害值的指针（供 ModifyIncomingDamage 修改）
	ReflectPctOut *float64//指向反伤千分比输出槽
	FatalSavedOut *bool   //指向致死拦截标记（before_fatal 事件监听置 true 即免死留 1 血）
	ChainDepth    int32   //当前事件递归深度（防反伤/被动死循环）
	Detail        string  //可读描述
}

/*
场景级 GAS 同步事件总线（记录最近调试日志并同步回调场景内事件处理器）
*/
type AbilityEventBus struct {
	listener       func(ev *GameEvent)      //统一分发回调（由 GAS Engine 挂载）
	entityLogs     map[int32][]string       //entityId -> 最近 12 条 GAS 事件日志（供调试面板）
}

/*
功能: NewAbilityEventBus 创建场景内同步 GAS 事件总线
*/
func NewAbilityEventBus(listener func(ev *GameEvent)) *AbilityEventBus {
	return &AbilityEventBus{
		listener:   listener,
		entityLogs: make(map[int32][]string, 16),
	}
}

/*
功能: Emit 同步发布一条 GAS 战斗事件并记录至实体的调试日志环形缓冲
*/
func (bus *AbilityEventBus) Emit(ev *GameEvent) {
	if ev == nil {
		return
	}
	if ev.EntityID > 0 {
		msg := ev.Type
		if ev.Detail != "" {
			msg = fmt.Sprintf("%s: %s", ev.Type, ev.Detail)
		}
		logs := append(bus.entityLogs[ev.EntityID], msg)
		if len(logs) > 12 {
			logs = logs[len(logs)-12:]
		}
		bus.entityLogs[ev.EntityID] = logs
	}
	if bus.listener != nil {
		bus.listener(ev)
	}
}

/*
功能: RecentEvents 返回指定实体最近 12 条 GAS 事件日志
*/
func (bus *AbilityEventBus) RecentEvents(entityID int32) []string {
	logs := bus.entityLogs[entityID]
	if len(logs) == 0 {
		return nil
	}
	out := make([]string, len(logs))
	copy(out, logs)
	return out
}

/*
功能: ClearEntity 移除已销毁实体的调试日志缓存
*/
func (bus *AbilityEventBus) ClearEntity(entityID int32) {
	delete(bus.entityLogs, entityID)
}
