package mmo

/*
持久化长效 GAS Status 状态快照（离线/跨图/跨服切服时携带恢复）
*/
type SavedStatus struct {
	StatusID       int32 //StatusConfig ID
	Stacks         int32 //当前叠加层数
	RemainMs       int64 //剩余持续毫秒（-1 表示永久）
	ExpireAtMs     int64 //逻辑到期时间戳（毫秒）
	SourcePlayerID int64 //施加来源玩家 ID（0 表示自身或系统）
}
