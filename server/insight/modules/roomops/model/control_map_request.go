package model

/*
Insight 运维后台地图控制请求（关闭私人演武房 / 清空 AI 英雄 / 重置野怪）
*/
type ControlMapRequest struct {
	GameNodeID int32  `json:"gameNodeId"` //承载该 MapActor 的同构 Game/Cross 节点 ID
	MapKey     string `json:"mapKey"`     //MapActor 唯一键
	Action     string `json:"action"`     //操作：close_private / clear_ai / reset_monsters
	Reason     string `json:"reason"`     //操作备注原因
}
