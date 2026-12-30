package bt

/*
GAS 行为树运行时黑板（每个 AbilityInstance 独占，单 goroutine 无锁读写）
*/
type Blackboard struct {
	data map[string]any //键值黑板数据
}

/*
功能: NewBlackboard 创建空黑板实例
*/
func NewBlackboard() *Blackboard {
	return &Blackboard{
		data: make(map[string]any, 16),
	}
}

/*
功能: Set 写入黑板变量
*/
func (bb *Blackboard) Set(key string, val any) {
	bb.data[key] = val
}

/*
功能: Get 读取黑板变量
*/
func (bb *Blackboard) Get(key string) (any, bool) {
	v, ok := bb.data[key]
	return v, ok
}

/*
功能: GetBool 读取布尔黑板变量
*/
func (bb *Blackboard) GetBool(key string) bool {
	if v, ok := bb.data[key].(bool); ok {
		return v
	}
	return false
}

/*
功能: GetInt 读取整型黑板变量
*/
func (bb *Blackboard) GetInt(key string) int {
	if v, ok := bb.data[key].(int); ok {
		return v
	}
	return 0
}

/*
功能: GetFloat32 读取 float32 黑板变量
*/
func (bb *Blackboard) GetFloat32(key string) float32 {
	if v, ok := bb.data[key].(float32); ok {
		return v
	}
	return 0
}

/*
功能: Delete 删除单个黑板键
*/
func (bb *Blackboard) Delete(key string) {
	delete(bb.data, key)
}

/*
功能: Clear 清空上一轮施法残留黑板数据
*/
func (bb *Blackboard) Clear() {
	for k := range bb.data {
		delete(bb.data, k)
	}
}
