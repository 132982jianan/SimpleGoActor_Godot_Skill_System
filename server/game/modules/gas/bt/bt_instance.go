package bt

/*
行为树运行时实例（持有根节点、黑板与当前活跃节点 ID 供调试面板实时观测）
*/
type Instance struct {
	root          Node        //行为树根节点
	blackboard    *Blackboard //技能实例独占黑板
	activeNodeID  string      //最近一次 Tick 执行到的节点 ID
}

/*
功能: NewInstance 创建行为树运行时实例
*/
func NewInstance(root Node, bb *Blackboard) *Instance {
	return &Instance{
		root:       root,
		blackboard: bb,
	}
}

/*
功能: Tick 推进一帧行为树执行
*/
func (inst *Instance) Tick(dtSec float64) Status {
	if inst == nil || inst.root == nil {
		return StatusSuccess
	}
	return inst.root.Tick(inst.blackboard, dtSec, &inst.activeNodeID)
}

/*
功能: Reset 重置整棵行为树并清空活跃节点记录
*/
func (inst *Instance) Reset() {
	if inst == nil {
		return
	}
	inst.activeNodeID = ""
	if inst.root != nil {
		inst.root.Reset()
	}
}

/*
功能: ActiveNodeID 返回当前正在执行的节点 ID
*/
func (inst *Instance) ActiveNodeID() string {
	if inst == nil {
		return ""
	}
	return inst.activeNodeID
}
