package engine

import (
	"fmt"
	"math"
	"math/rand/v2"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/gas/attribute"
	gasengine "simplegoactor/server/game/modules/gas/engine"
	"simplegoactor/server/game/modules/gas/eventbus"
)

/*
待刷新野怪计划条目
*/
type pendingMonsterRespawn struct {
	MonsterID  int32   //野怪配置 ID
	X          float32 //刷新 X
	Y          float32 //刷新 Y
	RespawnAt  int64   //逻辑刷新时间戳
	RespawnSec int32   //刷新间隔秒数
}

/*
向单个在线玩家会话异步投递协议帧的回调签名（绝不阻塞 MapActor 邮箱）
*/
type SessionPushFunc func(sessionID int64, msgID clientpb.MsgId, msg proto.Message)

/*
向玩家 PlayerActor 异步同步战斗成长（经验/击杀/阵亡/坐标）的回调签名（单向 Post 杜绝死锁）
*/
type PlayerProgressFunc func(playerID int64, expGain int64, pvpKills, pvpDeaths, monKills int32, mapID int32, mapKey string, x, y float32)

/*
单个 MapActor 独占的 MMO 20Hz 权威战斗世界引擎（实现 gas.WorldPort，零互斥锁）
*/
type MapWorldEngine struct {
	MapKey         string                     //MapActor 唯一键
	NodeName       string                     //当前承载节点名（如 game1 / cross2）
	MapCfg         *xls.MapConfig             //Luban 地图配置
	IsPrivate      bool                       //是否私人演武房
	AllowPvp       bool                       //是否允许 PVP
	Grid           *MapGrid                   //碰撞网格、墙体与传送阵
	Gas            *gasengine.GasEngine       //老李 GAS 技能引擎
	CueEmitter     *eventbus.CueEmitter       //每帧 Cue 与命中事件缓冲
	PushToSession  SessionPushFunc            //异步推包至 SessionActor
	ReportProgress PlayerProgressFunc         //异步上报成长至 PlayerActor

	nextEntityID     int32                           //场景递增实体 ID
	units            map[int32]*gasengine.CombatUnit //entityId -> 战斗实体
	player2EntityMap map[int64]int32                 //playerId -> entityId
	monsterRespawns  []pendingMonsterRespawn         //待复活野怪队列
	spawnerRespawnS  map[int32]int32                 //entityId -> 所属刷新点复活秒数
	debugSubs        map[int64]int32                 //subscriberPlayerId -> observedEntityId

	aiDecisionAccMs  int64 //AI 决策 200ms 累加器
	debugPushAccMs   int64 //GAS 调试快照 200ms 累加器
	unitStatDirty    map[int32]bool
	unitAbilityDirty map[int32]bool
}

/*
功能: NewMapWorldEngine 初始化单张 MMO 地图的权威世界引擎、GAS 引擎与初始野怪群
*/
func NewMapWorldEngine(
	mapKey string,
	nodeName string,
	mapCfg *xls.MapConfig,
	isPrivate bool,
	pushFn SessionPushFunc,
	progressFn PlayerProgressFunc,
) *MapWorldEngine {
	w := &MapWorldEngine{
		MapKey:           mapKey,
		NodeName:         nodeName,
		MapCfg:           mapCfg,
		IsPrivate:        isPrivate,
		AllowPvp:         mapCfg.AllowPvp,
		Grid:             NewMapGrid(mapCfg),
		CueEmitter:       eventbus.NewCueEmitter(),
		PushToSession:    pushFn,
		ReportProgress:   progressFn,
		units:            make(map[int32]*gasengine.CombatUnit, 32),
		player2EntityMap: make(map[int64]int32, 16),
		spawnerRespawnS:  make(map[int32]int32, 16),
		debugSubs:        make(map[int64]int32, 8),
		unitStatDirty:    make(map[int32]bool, 16),
		unitAbilityDirty: make(map[int32]bool, 16),
	}
	w.Gas = gasengine.NewGasEngine(config.Tables(), w)
	w.SpawnInitialMonsters()
	return w
}

// ==================== 实现 gasengine.WorldPort 接口 ====================

func (w *MapWorldEngine) NowMillis() int64          { return clock.NowMillis() }
func (w *MapWorldEngine) IsSafeZone() bool          { return !w.AllowPvp && w.MapCfg.Id == 1001 }
func (w *MapWorldEngine) MaxChainDepth() int32      { return config.Global().MaxChainDepth }
func (w *MapWorldEngine) DefaultCritMultPct() int32 { return config.Global().DefaultCritMultiplierPct }
func (w *MapWorldEngine) GetUnit(entityID int32) *gasengine.CombatUnit {
	return w.units[entityID]
}
func (w *MapWorldEngine) AllUnits() []*gasengine.CombatUnit {
	out := make([]*gasengine.CombatUnit, 0, len(w.units))
	for _, u := range w.units {
		out = append(out, u)
	}
	return out
}
func (w *MapWorldEngine) IsEnemy(a, b *gasengine.CombatUnit) bool {
	if a == nil || b == nil || a.EntityID == b.EntityID {
		return false
	}
	// 双方都是野怪则互为友方
	if a.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER && b.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER {
		return false
	}
	// 一方为野怪另一方为玩家/AI英雄 -> 互为敌对
	if a.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER || b.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER {
		return true
	}
	// 英雄之间（玩家与玩家、玩家与AI英雄）：安全区禁 PVP
	if !w.AllowPvp {
		return false
	}
	if a.Camp == 0 || b.Camp == 0 {
		return true
	}
	return a.Camp != b.Camp
}
func (w *MapWorldEngine) IsAlly(a, b *gasengine.CombatUnit) bool {
	if a == nil || b == nil {
		return false
	}
	if a.EntityID == b.EntityID {
		return true
	}
	return !w.IsEnemy(a, b)
}
func (w *MapWorldEngine) RaycastMove(fromX, fromY, toX, toY float32) (float32, float32, bool) {
	return w.Grid.RaycastMove(fromX, fromY, toX, toY, 20)
}
func (w *MapWorldEngine) IsPointBlocked(x, y float32) bool {
	return w.Grid.IsBlocked(x, y, 8)
}
func (w *MapWorldEngine) EmitCue(cue *clientpb.GameplayCueEvent) {
	w.CueEmitter.EmitCue(cue)
}
func (w *MapWorldEngine) EmitHit(hit *clientpb.CombatHitEvent) {
	w.CueEmitter.EmitHit(hit)
}
func (w *MapWorldEngine) NotifyUnitStatDirty(unit *gasengine.CombatUnit) {
	if unit != nil {
		w.unitStatDirty[unit.EntityID] = true
	}
}
func (w *MapWorldEngine) NotifyUnitAbilityDirty(unit *gasengine.CombatUnit) {
	if unit != nil {
		w.unitAbilityDirty[unit.EntityID] = true
	}
}
func (w *MapWorldEngine) NotifyTaunt(victim, taunter *gasengine.CombatUnit, durationMs int64) {
	if victim == nil || taunter == nil {
		return
	}
	victim.TauntTargetID = taunter.EntityID
	victim.TauntUntilMs = w.NowMillis() + durationMs
}

/*
功能: OnUnitKilled 处理实体阵亡（玩家设置复活倒计时并异步回报战绩；野怪进入定时刷新队列并奖励经验）
*/
func (w *MapWorldEngine) OnUnitKilled(killer, victim *gasengine.CombatUnit) {
	if victim == nil {
		return
	}
	nowMs := w.NowMillis()
	switch victim.EntityType {
	case clientpb.MapEntityType_ENTITY_TYPE_PLAYER:
		delaySec := int64(config.Global().RespawnDelaySec)
		if delaySec <= 0 {
			delaySec = 3
		}
		victim.RespawnReadyMs = nowMs + delaySec*1000
		if w.ReportProgress != nil && victim.PlayerID > 0 {
			w.ReportProgress(victim.PlayerID, 0, 0, 1, 0, w.MapCfg.Id, w.MapKey, victim.X, victim.Y)
		}
		if killer != nil && killer.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER && killer.PlayerID > 0 && w.ReportProgress != nil {
			w.ReportProgress(killer.PlayerID, 150, 1, 0, 0, w.MapCfg.Id, w.MapKey, killer.X, killer.Y)
		}

	case clientpb.MapEntityType_ENTITY_TYPE_AI_HERO:
		// AI 英雄陪练 3 秒后原地自动满血复活，方便持续练习连招
		victim.RespawnReadyMs = nowMs + 3000
		if killer != nil && killer.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER && killer.PlayerID > 0 && w.ReportProgress != nil {
			w.ReportProgress(killer.PlayerID, 120, 1, 0, 0, w.MapCfg.Id, w.MapKey, killer.X, killer.Y)
		}

	case clientpb.MapEntityType_ENTITY_TYPE_MONSTER:
		if killer != nil && killer.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER && killer.PlayerID > 0 && w.ReportProgress != nil {
			w.ReportProgress(killer.PlayerID, victim.ExpReward, 0, 0, 1, w.MapCfg.Id, w.MapKey, killer.X, killer.Y)
		}
		respawnSec := w.spawnerRespawnS[victim.EntityID]
		if respawnSec > 0 {
			w.monsterRespawns = append(w.monsterRespawns, pendingMonsterRespawn{
				MonsterID:  victim.MonsterID,
				X:          victim.HomeX,
				Y:          victim.HomeY,
				RespawnAt:  nowMs + int64(respawnSec)*1000,
				RespawnSec: respawnSec,
			})
		}
		delete(w.units, victim.EntityID)
		delete(w.spawnerRespawnS, victim.EntityID)
		w.Gas.EventBus().ClearEntity(victim.EntityID)
		w.Broadcast(&clientpb.MapEntityChangePush{
			RemoveEntityIds: []int32{victim.EntityID},
		}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	}
}

// ==================== 场景单位与玩家管理 ====================

/*
功能: SpawnInitialMonsters 按 Luban MapConfig.MonsterSpawns 刷新野外怪物与精英首领
*/
func (w *MapWorldEngine) SpawnInitialMonsters() {
	tables := config.Tables()
	for _, sp := range w.Grid.Spawners {
		monCfg := tables.TbMonsterConfig.Get(sp.MonsterID)
		if monCfg == nil {
			continue
		}
		for i := int32(0); i < sp.Count; i++ {
			angle := float64(i) * (2 * math.Pi / math.Max(1, float64(sp.Count)))
			ox := sp.X + float32(math.Cos(angle)*70)
			oy := sp.Y + float32(math.Sin(angle)*70)
			if sp.Count == 1 {
				ox, oy = sp.X, sp.Y
			}
			w.spawnMonsterAt(monCfg, ox, oy, sp.RespawnSec)
		}
	}
}

func (w *MapWorldEngine) spawnMonsterAt(monCfg *xls.MonsterConfig, x, y float32, respawnSec int32) *gasengine.CombatUnit {
	w.nextEntityID++
	u := gasengine.NewMonsterCombatUnit(w.Gas, w.nextEntityID, monCfg, x, y)
	w.units[u.EntityID] = u
	if respawnSec > 0 {
		w.spawnerRespawnS[u.EntityID] = respawnSec
	}
	return u
}

/*
功能: SpawnAIHero 在竞技场或私人房召唤指定职业的 AI 英雄陪练（挂载完整 6 技能 GAS 组件）
*/
func (w *MapWorldEngine) SpawnAIHero(heroID int32, level int32, camp int32, x, y float32) *gasengine.CombatUnit {
	tables := config.Tables()
	heroCfg := tables.TbHeroConfig.Get(heroID)
	if heroCfg == nil {
		heroCfg = tables.TbHeroConfig.Get(1)
		heroID = 1
	}
	if level <= 0 {
		level = 3
	}
	w.nextEntityID++
	aiName := fmt.Sprintf("[AI]%s#%d", heroCfg.Name, w.nextEntityID)
	u := gasengine.NewHeroCombatUnit(
		w.Gas, w.nextEntityID, clientpb.MapEntityType_ENTITY_TYPE_AI_HERO,
		0, 0, aiName, heroID, level, camp, x, y,
		4, 4, 4, 4, nil,
	)
	u.HomeX = x
	u.HomeY = y
	w.units[u.EntityID] = u
	w.Broadcast(&clientpb.MapEntityChangePush{
		AddOrUpdate: []*clientpb.MapEntityInfo{u.BuildEntityInfo(w.NowMillis())},
	}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	return u
}

/*
功能: SpawnMonster 手动在指定位置召唤野怪（私人房/竞技场测试用）
*/
func (w *MapWorldEngine) SpawnMonster(monsterID int32, x, y float32) *gasengine.CombatUnit {
	monCfg := config.Tables().TbMonsterConfig.Get(monsterID)
	if monCfg == nil {
		return nil
	}
	u := w.spawnMonsterAt(monCfg, x, y, 0)
	w.Broadcast(&clientpb.MapEntityChangePush{
		AddOrUpdate: []*clientpb.MapEntityInfo{u.BuildEntityInfo(w.NowMillis())},
	}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	return u
}

/*
功能: ClearAllAIHeroes 清空当前地图全部 AI 英雄陪练
*/
func (w *MapWorldEngine) ClearAllAIHeroes() int32 {
	var removed []int32
	for id, u := range w.units {
		if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_AI_HERO {
			removed = append(removed, id)
		}
	}
	for _, id := range removed {
		delete(w.units, id)
		w.Gas.EventBus().ClearEntity(id)
	}
	if len(removed) > 0 {
		w.Broadcast(&clientpb.MapEntityChangePush{RemoveEntityIds: removed}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	}
	return int32(len(removed))
}

/*
功能: ResetMonsters 清空并重新按 MapConfig 刷新本图全部野怪
*/
func (w *MapWorldEngine) ResetMonsters() int32 {
	var removed []int32
	for id, u := range w.units {
		if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER {
			removed = append(removed, id)
		}
	}
	for _, id := range removed {
		delete(w.units, id)
		delete(w.spawnerRespawnS, id)
		w.Gas.EventBus().ClearEntity(id)
	}
	w.monsterRespawns = nil
	if len(removed) > 0 {
		w.Broadcast(&clientpb.MapEntityChangePush{RemoveEntityIds: removed}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	}
	w.SpawnInitialMonsters()
	var added []*clientpb.MapEntityInfo
	nowMs := w.NowMillis()
	for _, u := range w.units {
		if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_MONSTER {
			added = append(added, u.BuildEntityInfo(nowMs))
		}
	}
	if len(added) > 0 {
		w.Broadcast(&clientpb.MapEntityChangePush{AddOrUpdate: added}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	}
	return int32(len(added))
}

/*
功能: AddOrUpdatePlayer 让真人玩家实体进入地图并向同图其他玩家广播
*/
func (w *MapWorldEngine) AddOrUpdatePlayer(
	playerID int64,
	sessionID int64,
	nickname string,
	heroID int32,
	level int32,
	spawnX, spawnY float32,
	allocStr, allocInt, allocAgi, allocVit int32,
	learnedTalents []int32,
) *gasengine.CombatUnit {
	nowMs := w.NowMillis()
	if existID, exists := w.player2EntityMap[playerID]; exists {
		if existUnit := w.units[existID]; existUnit != nil {
			existUnit.SessionID = sessionID
			return existUnit
		}
	}
	if spawnX <= 0 || spawnY <= 0 || w.Grid.IsBlocked(spawnX, spawnY, 24) {
		spawnX = float32(w.MapCfg.SpawnX)
		spawnY = float32(w.MapCfg.SpawnY)
	}
	w.nextEntityID++
	u := gasengine.NewHeroCombatUnit(
		w.Gas, w.nextEntityID, clientpb.MapEntityType_ENTITY_TYPE_PLAYER,
		playerID, sessionID, nickname, heroID, level, 0, spawnX, spawnY,
		allocStr, allocInt, allocAgi, allocVit, learnedTalents,
	)
	w.units[u.EntityID] = u
	w.player2EntityMap[playerID] = u.EntityID

	w.BroadcastExcept(playerID, &clientpb.MapEntityChangePush{
		AddOrUpdate: []*clientpb.MapEntityInfo{u.BuildEntityInfo(nowMs)},
	}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	return u
}

/*
功能: RemovePlayer 将玩家移出当前地图并广播移除
*/
func (w *MapWorldEngine) RemovePlayer(playerID int64) *gasengine.CombatUnit {
	entID, exists := w.player2EntityMap[playerID]
	if !exists {
		return nil
	}
	u := w.units[entID]
	delete(w.player2EntityMap, playerID)
	delete(w.units, entID)
	delete(w.debugSubs, playerID)
	w.Gas.EventBus().ClearEntity(entID)
	w.Broadcast(&clientpb.MapEntityChangePush{RemoveEntityIds: []int32{entID}}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	return u
}

/*
功能: GetPlayerUnit 按 playerId 查找场景中的玩家战斗实体
*/
func (w *MapWorldEngine) GetPlayerUnit(playerID int64) *gasengine.CombatUnit {
	entID, ok := w.player2EntityMap[playerID]
	if !ok {
		return nil
	}
	return w.units[entID]
}

/*
功能: SetDebugSub 设置玩家当前订阅的 GAS 调试目标实体 ID（0 取消）
*/
func (w *MapWorldEngine) SetDebugSub(playerID int64, targetEntityID int32) *clientpb.GasDebugSnapshot {
	if targetEntityID <= 0 {
		delete(w.debugSubs, playerID)
		return nil
	}
	target := w.units[targetEntityID]
	if target == nil {
		return nil
	}
	w.debugSubs[playerID] = targetEntityID
	return target.BuildGasDebugSnapshot(w.Gas, w.NowMillis())
}

/*
功能: PlayerCount 返回当前图内真人玩家数
*/
func (w *MapWorldEngine) PlayerCount() int32 {
	return int32(len(w.player2EntityMap))
}

/*
功能: UnitCounts 统计玩家/AI英雄/野怪数量（供列表与 Insight 监控）
*/
func (w *MapWorldEngine) UnitCounts() (players, aiHeroes, monsters int32) {
	for _, u := range w.units {
		switch u.EntityType {
		case clientpb.MapEntityType_ENTITY_TYPE_PLAYER:
			players++
		case clientpb.MapEntityType_ENTITY_TYPE_AI_HERO:
			aiHeroes++
		case clientpb.MapEntityType_ENTITY_TYPE_MONSTER:
			monsters++
		}
	}
	return
}

// ==================== 20Hz 核心世界心跳 ====================

/*
功能: Tick 推进 50ms 权威世界步进：玩家移动 -> AI/野怪状态机 -> GAS 引擎 -> 野怪复活 -> 批量增量异步推送
*/
func (w *MapWorldEngine) Tick(dtMs int64, nowMs int64) {
	dtSec := float64(dtMs) / 1000.0

	// 1. 驱动玩家与 AI 单位按移动向量平滑步进（受眩晕/定身阻断与墙体碰撞约束）
	w.tickMovement(dtSec)

	// 2. 每 200ms 驱动 AI 英雄（6 技能）与野怪（巡逻/追击/嘲讽/GAS 技能）状态机决策
	w.aiDecisionAccMs += dtMs
	if w.aiDecisionAccMs >= 200 {
		w.aiDecisionAccMs -= 200
		w.tickAIDecisions(nowMs)
	}

	// 3. 驱动 GAS 引擎（回蓝、Status 周期/过期、行为树、投射物、魔法场/陷阱）
	w.Gas.Tick(dtSec, dtMs, nowMs)

	// 4. 驱动死亡 AI 英雄自动复活与野怪刷新队列
	w.tickRespawns(nowMs)

	// 5. 批量聚合并异步推送全部脏状态给本图在线玩家
	w.flushFrameBroadcasts(dtMs, nowMs)
}

func (w *MapWorldEngine) tickMovement(dtSec float64) {
	for _, u := range w.units {
		if !u.Alive || !u.Moving {
			continue
		}
		if u.Tags.HasTag("state.stunned", true) || u.Tags.HasTag("state.rooted", true) {
			u.Moving = false
			u.MoveDirX = 0
			u.MoveDirY = 0
			u.MoveDirty = true
			continue
		}
		spd := float32(u.Attrs.Get(attribute.AttrMoveSpeed))
		step := spd * float32(dtSec)
		wantX := u.X + u.MoveDirX*step
		wantY := u.Y + u.MoveDirY*step
		nx, ny, hitWall := w.Grid.RaycastMove(u.X, u.Y, wantX, wantY, 20)
		// 沿墙滑动优化（单轴分别尝试）
		if hitWall {
			tx, _, _ := w.Grid.RaycastMove(u.X, u.Y, wantX, u.Y, 20)
			_, ty, _ := w.Grid.RaycastMove(tx, u.Y, tx, wantY, 20)
			nx, ny = tx, ty
		}
		if nx != u.X || ny != u.Y {
			u.X = nx
			u.Y = ny
			u.MoveDirty = true
		}
	}
}

func (w *MapWorldEngine) tickAIDecisions(nowMs int64) {
	for _, u := range w.units {
		if !u.Alive || u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER {
			continue
		}
		if u.Tags.HasTag("state.stunned", true) {
			u.Moving = false
			continue
		}

		// 1. 优先响应嘲讽目标，否则检索仇恨范围内最近敌方单位
		var target *gasengine.CombatUnit
		if u.TauntTargetID > 0 && nowMs < u.TauntUntilMs {
			if t := w.units[u.TauntTargetID]; t != nil && t.Alive {
				target = t
			}
		} else {
			u.TauntTargetID = 0
		}
		searchRange := u.AggroRange
		if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_AI_HERO {
			searchRange = 750
		}
		if target == nil {
			bestDist := searchRange
			for _, cand := range w.units {
				if !cand.Alive || !w.IsEnemy(u, cand) {
					continue
				}
				d := u.DistanceTo(cand)
				if d < bestDist {
					bestDist = d
					target = cand
				}
			}
		}

		// 2. 无敌方目标时返回出生点附近待机
		if target == nil {
			dHome := u.DistanceToPoint(u.HomeX, u.HomeY)
			if dHome > 40 {
				dx := (u.HomeX - u.X) / dHome
				dy := (u.HomeY - u.Y) / dHome
				u.MoveDirX, u.MoveDirY = dx, dy
				u.Facing = float32(math.Atan2(float64(dy), float64(dx)))
				u.Moving = true
			} else {
				u.Moving = false
			}
			continue
		}

		// 3. 有目标时朝向目标并优先施放冷却就绪的 GAS 技能（AI 英雄轮换使用 6 技能，野怪按模板技能表施放）
		dist := u.DistanceTo(target)
		dx := (target.X - u.X) / float32(math.Max(1, float64(dist)))
		dy := (target.Y - u.Y) / float32(math.Max(1, float64(dist)))
		u.Facing = float32(math.Atan2(float64(dy), float64(dx)))

		casted := false
		abilityIDs := u.Abilities.ActiveAbilityIDs()
		// 优先尝试高槽位冷却就绪技能，增加战斗多样性
		for i := len(abilityIDs) - 1; i >= 0; i-- {
			abInst := u.Abilities.Get(abilityIDs[i])
			if abInst == nil || abInst.Config.Archetype == "PASSIVE" {
				continue
			}
			if abInst.Config.Archetype == "TOGGLE" || abInst.Config.Archetype == "SACRIFICE" {
				if abInst.ToggleActive {
					continue
				}
			}
			castRange := float32(abInst.Config.CastRange)
			if castRange <= 0 {
				castRange = float32(abInst.Config.AoeRadius)
			}
			if castRange <= 0 {
				castRange = 160
			}
			if dist <= castRange+20 {
				code, _ := u.Abilities.TryActivate(abInst.Config.Id, gasengine.CastContext{
					TargetEntityID: target.EntityID,
					AimX:           target.X,
					AimY:           target.Y,
					DirX:           dx,
					DirY:           dy,
				}, nowMs)
				if code == clientpb.ErrorCode_OK {
					casted = true
					break
				}
			}
		}

		// 4. 若距离超过最佳攻击距离则追击靠近
		preferDist := u.AttackRange
		if preferDist <= 0 {
			preferDist = 110
			if u.HeroID == 2 || u.HeroID == 4 || u.HeroID == 5 {
				preferDist = 300
			}
		}
		if !casted && dist > preferDist {
			u.MoveDirX, u.MoveDirY = dx, dy
			u.Moving = true
		} else if dist < preferDist*0.6 && (u.HeroID == 2 || u.HeroID == 5) && rand.IntN(4) == 0 {
			// 远程 AI 英雄小幅拉扯风筝
			u.MoveDirX, u.MoveDirY = -dx, -dy
			u.Moving = true
		} else {
			u.Moving = false
		}
	}
}

func (w *MapWorldEngine) tickRespawns(nowMs int64) {
	// 1. 阵亡的 AI 英雄陪练到期自动原地满血复活
	for _, u := range w.units {
		if u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_AI_HERO && !u.Alive && u.RespawnReadyMs > 0 && nowMs >= u.RespawnReadyMs {
			u.Alive = true
			u.RespawnReadyMs = 0
			u.X, u.Y = u.HomeX, u.HomeY
			u.Attrs.SetHP(u.Attrs.Get(attribute.AttrMaxHealth))
			u.Attrs.SetMP(u.Attrs.Get(attribute.AttrMaxMana))
			u.MoveDirty = true
			w.unitStatDirty[u.EntityID] = true
		}
	}

	// 2. 野外怪物定时刷新
	if len(w.monsterRespawns) == 0 {
		return
	}
	tables := config.Tables()
	kept := w.monsterRespawns[:0]
	var newlySpawned []*clientpb.MapEntityInfo
	for _, item := range w.monsterRespawns {
		if nowMs >= item.RespawnAt {
			if monCfg := tables.TbMonsterConfig.Get(item.MonsterID); monCfg != nil {
				u := w.spawnMonsterAt(monCfg, item.X, item.Y, item.RespawnSec)
				newlySpawned = append(newlySpawned, u.BuildEntityInfo(nowMs))
			}
		} else {
			kept = append(kept, item)
		}
	}
	w.monsterRespawns = kept
	if len(newlySpawned) > 0 {
		w.Broadcast(&clientpb.MapEntityChangePush{AddOrUpdate: newlySpawned}, clientpb.MsgId_MAP_ENTITY_CHANGE_PUSH)
	}
}

func (w *MapWorldEngine) flushFrameBroadcasts(dtMs int64, nowMs int64) {
	if len(w.player2EntityMap) == 0 {
		// 无人在线时清空缓冲，避免内存积压
		w.CueEmitter.DrainCues()
		w.CueEmitter.DrainHits()
		w.Gas.Carriers().DrainProjectilePush()
		w.Gas.Carriers().DrainMagicFieldPush()
		return
	}

	// 1. 合并移动增量
	var moves []*clientpb.EntityMoveState
	var statDeltas []*clientpb.EntityStatDelta
	for _, u := range w.units {
		if u.MoveDirty {
			u.MoveDirty = false
			moves = append(moves, &clientpb.EntityMoveState{
				EntityId: u.EntityID,
				X:        u.X,
				Y:        u.Y,
				Facing:   u.Facing,
				Moving:   u.Moving,
			})
		}
		if u.Attrs.ConsumeDirty() || w.unitStatDirty[u.EntityID] {
			delete(w.unitStatDirty, u.EntityID)
			statDeltas = append(statDeltas, u.BuildStatDelta())
		}
		if u.Statuses.ConsumeDirty() {
			w.Broadcast(&clientpb.MapStatusChangePush{
				EntityId: u.EntityID,
				Statuses: u.Statuses.BuildStatusSnapshots(nowMs),
			}, clientpb.MsgId_MAP_STATUS_CHANGE_PUSH)
		}
		if u.Tags.ConsumeDirty() {
			w.Broadcast(&clientpb.MapTagChangePush{
				EntityId: u.EntityID,
				Tags:     u.Tags.DirectTags(),
			}, clientpb.MsgId_MAP_TAG_CHANGE_PUSH)
		}
		if (u.Abilities.ConsumeDirty() || w.unitAbilityDirty[u.EntityID]) && u.EntityType == clientpb.MapEntityType_ENTITY_TYPE_PLAYER && u.SessionID > 0 {
			delete(w.unitAbilityDirty, u.EntityID)
			w.PushToSession(u.SessionID, clientpb.MsgId_MAP_ABILITY_STATE_PUSH, &clientpb.MapAbilityStatePush{
				Abilities: u.Abilities.BuildRuntimeInfos(),
			})
		}
	}

	if len(moves) > 0 {
		w.Broadcast(&clientpb.MapMovePush{Moves: moves}, clientpb.MsgId_MAP_MOVE_PUSH)
	}
	if len(statDeltas) > 0 {
		w.Broadcast(&clientpb.MapEntityStatPush{Deltas: statDeltas}, clientpb.MsgId_MAP_ENTITY_STAT_PUSH)
	}
	if hits := w.CueEmitter.DrainHits(); len(hits) > 0 {
		w.Broadcast(&clientpb.MapCombatHitPush{Hits: hits}, clientpb.MsgId_MAP_COMBAT_HIT_PUSH)
	}
	if cues := w.CueEmitter.DrainCues(); len(cues) > 0 {
		w.Broadcast(&clientpb.MapCuePush{Cues: cues}, clientpb.MsgId_MAP_CUE_PUSH)
	}
	if projPush := w.Gas.Carriers().DrainProjectilePush(); projPush != nil {
		w.Broadcast(projPush, clientpb.MsgId_MAP_PROJECTILE_PUSH)
	}
	if fieldPush := w.Gas.Carriers().DrainMagicFieldPush(); fieldPush != nil {
		w.Broadcast(fieldPush, clientpb.MsgId_MAP_MAGIC_FIELD_PUSH)
	}

	// 2. 每 200ms 向打开 GAS 调试面板的玩家定向推送目标实体深度快照
	w.debugPushAccMs += dtMs
	if w.debugPushAccMs >= 200 {
		w.debugPushAccMs -= 200
		for subPlayerID, targetEntID := range w.debugSubs {
			subUnit := w.GetPlayerUnit(subPlayerID)
			targetUnit := w.units[targetEntID]
			if subUnit == nil || subUnit.SessionID <= 0 || targetUnit == nil {
				continue
			}
			w.PushToSession(subUnit.SessionID, clientpb.MsgId_MAP_GAS_DEBUG_PUSH, &clientpb.MapGasDebugPush{
				Snap: targetUnit.BuildGasDebugSnapshot(w.Gas, nowMs),
			})
		}
	}
}

/*
功能: Broadcast 向本图全部在线玩家异步广播协议消息
*/
func (w *MapWorldEngine) Broadcast(msg proto.Message, msgID clientpb.MsgId) {
	if w.PushToSession == nil {
		return
	}
	for _, entID := range w.player2EntityMap {
		if u := w.units[entID]; u != nil && u.SessionID > 0 {
			w.PushToSession(u.SessionID, msgID, msg)
		}
	}
}

/*
功能: BroadcastExcept 向本图除指定玩家外的全部在线玩家异步广播协议消息
*/
func (w *MapWorldEngine) BroadcastExcept(excludePlayerID int64, msg proto.Message, msgID clientpb.MsgId) {
	if w.PushToSession == nil {
		return
	}
	for pid, entID := range w.player2EntityMap {
		if pid == excludePlayerID {
			continue
		}
		if u := w.units[entID]; u != nil && u.SessionID > 0 {
			w.PushToSession(u.SessionID, msgID, msg)
		}
	}
}
