package eventbus

import "simplegoactor/server/common/proto/clientpb"

/*
每帧 Cue 表现与战斗命中事件聚合缓冲器（彻底分离服务端逻辑与前端 Canvas 渲染）
*/
type CueEmitter struct {
	cues []*clientpb.GameplayCueEvent //本帧产生的 GameplayCue 列表
	hits []*clientpb.CombatHitEvent   //本帧产生的伤害/治疗/护盾/免疫命中事件列表
}

/*
功能: NewCueEmitter 创建帧级 Cue 与命中事件聚合器
*/
func NewCueEmitter() *CueEmitter {
	return &CueEmitter{
		cues: make([]*clientpb.GameplayCueEvent, 0, 16),
		hits: make([]*clientpb.CombatHitEvent, 0, 16),
	}
}

/*
功能: EmitCue 追加一条视觉表现 Cue 事件
*/
func (emitter *CueEmitter) EmitCue(cue *clientpb.GameplayCueEvent) {
	if cue == nil || cue.GetCueId() == "" {
		return
	}
	emitter.cues = append(emitter.cues, cue)
}

/*
功能: EmitHit 追加一条战斗结算命中事件
*/
func (emitter *CueEmitter) EmitHit(hit *clientpb.CombatHitEvent) {
	if hit == nil {
		return
	}
	emitter.hits = append(emitter.hits, hit)
}

/*
功能: DrainCues 取出并清空本帧累积的全部 Cue 事件
*/
func (emitter *CueEmitter) DrainCues() []*clientpb.GameplayCueEvent {
	if len(emitter.cues) == 0 {
		return nil
	}
	out := emitter.cues
	emitter.cues = make([]*clientpb.GameplayCueEvent, 0, 16)
	return out
}

/*
功能: DrainHits 取出并清空本帧累积的全部战斗命中事件
*/
func (emitter *CueEmitter) DrainHits() []*clientpb.CombatHitEvent {
	if len(emitter.hits) == 0 {
		return nil
	}
	out := emitter.hits
	emitter.hits = make([]*clientpb.CombatHitEvent, 0, 16)
	return out
}
