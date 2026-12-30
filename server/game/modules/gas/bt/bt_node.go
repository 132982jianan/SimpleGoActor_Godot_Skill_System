package bt

// Status 行为树节点执行状态枚举（对标老李 GAS BTNode.Status）
type Status int

const (
	StatusRunning Status = iota //执行中（下一 Tick 继续）
	StatusSuccess               //执行成功
	StatusFailure               //执行失败
)

/*
行为树节点统一接口
*/
type Node interface {
	ID() string
	Tick(bb *Blackboard, dtSec float64, activeNodeOut *string) Status
	Reset()
}

/*
顺序组合节点（BTSequence）：依次执行子节点，全部成功返回 SUCCESS，任一 RUNNING 挂起，任一失败返回 FAILURE
*/
type SequenceNode struct {
	id       string //节点标识（供调试抽屉高亮）
	children []Node //有序子节点列表
	index    int    //当前执行到的子节点索引
}

/*
功能: NewSequence 创建顺序组合节点
*/
func NewSequence(id string, children ...Node) *SequenceNode {
	return &SequenceNode{id: id, children: children}
}

/*
功能: ID 返回节点 ID
*/
func (n *SequenceNode) ID() string {
	return n.id
}

/*
功能: Tick 按顺序推进子节点执行
*/
func (n *SequenceNode) Tick(bb *Blackboard, dtSec float64, activeNodeOut *string) Status {
	for n.index < len(n.children) {
		child := n.children[n.index]
		st := child.Tick(bb, dtSec, activeNodeOut)
		if st == StatusRunning {
			return StatusRunning
		}
		if st == StatusFailure {
			n.Reset()
			return StatusFailure
		}
		n.index++
	}
	n.Reset()
	return StatusSuccess
}

/*
功能: Reset 重置自身及全部子节点状态
*/
func (n *SequenceNode) Reset() {
	n.index = 0
	for _, c := range n.children {
		c.Reset()
	}
}

/*
等待计时节点（BTWait）：用于前摇 preCastMs 与后摇 postCastMs
*/
type WaitNode struct {
	id       string  //节点标识
	duration float64 //等待总秒数
	elapsed  float64 //已等待秒数
}

/*
功能: NewWait 创建等待计时节点
*/
func NewWait(id string, durationSec float64) *WaitNode {
	return &WaitNode{id: id, duration: durationSec}
}

/*
功能: ID 返回节点 ID
*/
func (n *WaitNode) ID() string {
	return n.id
}

/*
功能: Tick 累加计时，达到 duration 后返回 SUCCESS
*/
func (n *WaitNode) Tick(_ *Blackboard, dtSec float64, activeNodeOut *string) Status {
	*activeNodeOut = n.id
	if n.duration <= 0 {
		return StatusSuccess
	}
	n.elapsed += dtSec
	if n.elapsed >= n.duration {
		n.elapsed = 0
		return StatusSuccess
	}
	return StatusRunning
}

/*
功能: Reset 归零等待计时器
*/
func (n *WaitNode) Reset() {
	n.elapsed = 0
}

/*
信号等待节点（BTWaitSignal）：用于老李 GAS 连击窗口，在 timeoutSec 内收到黑板 signalKey=true 即成功推进连击段，超时返回 FAILURE 结束连击
*/
type WaitSignalNode struct {
	id        string  //节点标识
	signalKey string  //监听的黑板布尔键名（如 "event_input_received"）
	timeout   float64 //连击窗口最大等待秒数
	elapsed   float64 //已等待秒数
}

/*
功能: NewWaitSignal 创建信号等待节点
*/
func NewWaitSignal(id string, signalKey string, timeoutSec float64) *WaitSignalNode {
	return &WaitSignalNode{id: id, signalKey: signalKey, timeout: timeoutSec}
}

/*
功能: ID 返回节点 ID
*/
func (n *WaitSignalNode) ID() string {
	return n.id
}

/*
功能: Tick 检查信号是否到达或窗口是否超时
*/
func (n *WaitSignalNode) Tick(bb *Blackboard, dtSec float64, activeNodeOut *string) Status {
	*activeNodeOut = n.id
	if bb.GetBool(n.signalKey) {
		bb.Set(n.signalKey, false)
		n.elapsed = 0
		return StatusSuccess
	}
	n.elapsed += dtSec
	if n.elapsed >= n.timeout {
		n.elapsed = 0
		return StatusFailure
	}
	return StatusRunning
}

/*
功能: Reset 归零等待窗口
*/
func (n *WaitSignalNode) Reset() {
	n.elapsed = 0
}

/*
周期重复装饰节点（BTRepeatPeriodic）：用于老李 GAS SacrificeAbility 献祭光环与持续引导，每 intervalSec 触发一次子节点直到子节点返回 FAILURE
*/
type RepeatPeriodicNode struct {
	id          string  //节点标识
	intervalSec float64 //周期触发间隔（秒）
	child       Node    //周期执行的动作节点
	elapsed     float64 //当前周期累计秒数
	firstFired  bool    //是否已完成首次立即触发
}

/*
功能: NewRepeatPeriodic 创建周期重复执行节点
*/
func NewRepeatPeriodic(id string, intervalSec float64, child Node) *RepeatPeriodicNode {
	if intervalSec <= 0.05 {
		intervalSec = 0.5
	}
	return &RepeatPeriodicNode{id: id, intervalSec: intervalSec, child: child}
}

/*
功能: ID 返回节点 ID
*/
func (n *RepeatPeriodicNode) ID() string {
	return n.id
}

/*
功能: Tick 按周期间隔重复驱动子节点，子节点返回 FAILURE 时结束循环
*/
func (n *RepeatPeriodicNode) Tick(bb *Blackboard, dtSec float64, activeNodeOut *string) Status {
	*activeNodeOut = n.id
	if !n.firstFired {
		n.firstFired = true
		st := n.child.Tick(bb, dtSec, activeNodeOut)
		if st == StatusFailure {
			n.Reset()
			return StatusSuccess
		}
		return StatusRunning
	}
	n.elapsed += dtSec
	if n.elapsed >= n.intervalSec {
		n.elapsed -= n.intervalSec
		st := n.child.Tick(bb, dtSec, activeNodeOut)
		if st == StatusFailure {
			n.Reset()
			return StatusSuccess
		}
	}
	return StatusRunning
}

/*
功能: Reset 重置周期状态与子节点
*/
func (n *RepeatPeriodicNode) Reset() {
	n.elapsed = 0
	n.firstFired = false
	if n.child != nil {
		n.child.Reset()
	}
}

/*
动作叶子节点（BTAction）：封装任意瞬时 GAS 动作（PlayAnim / CommitCooldown / CommitCost / TargetSearch / ApplyEffect / SpawnProjectile / SpawnMagicField）
*/
type ActionNode struct {
	id string                           //节点标识
	fn func(bb *Blackboard) Status      //执行闭包
}

/*
功能: NewAction 创建动作叶子节点
*/
func NewAction(id string, fn func(bb *Blackboard) Status) *ActionNode {
	return &ActionNode{id: id, fn: fn}
}

/*
功能: ID 返回节点 ID
*/
func (n *ActionNode) ID() string {
	return n.id
}

/*
功能: Tick 执行动作闭包并记录当前活跃节点 ID
*/
func (n *ActionNode) Tick(bb *Blackboard, _ float64, activeNodeOut *string) Status {
	*activeNodeOut = n.id
	if n.fn == nil {
		return StatusSuccess
	}
	return n.fn(bb)
}

/*
功能: Reset 瞬时动作无内部状态
*/
func (n *ActionNode) Reset() {
}
