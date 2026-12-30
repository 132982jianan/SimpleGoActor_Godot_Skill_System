package actor

import "fmt"

/*
MapActor 全局唯一路由键（公共图如 "pub:1001:1"，私人演武房为 6 位房号如 "518293"）
*/
type MapActorID struct {
	MapKey string //地图实例唯一键
}

/*
功能: String 返回可读的 MapActor 标识
*/
func (mapActorID MapActorID) String() string {
	return fmt.Sprintf("MapActor(%s)", mapActorID.MapKey)
}
