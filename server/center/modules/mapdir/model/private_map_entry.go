package model

/*
全局私人演武房路由条目（维护在 Center MapDirectoryActor 内存中）
*/
type PrivateMapEntry struct {
	RoomCode   string //6 位唯一数字房号
	GameNodeID int32  //承载该私人演武房 MapActor 的同构 Game 节点 ID
	MapID      int32  //地图模板 ID（1004）
	Title      string //房间自定义标题
	CreatorID  int64  //房主玩家 ID
	CreatedAt  int64  //创建时间戳（毫秒）
}
