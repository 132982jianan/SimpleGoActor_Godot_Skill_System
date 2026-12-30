package actor

import "fmt"

const MapDirectorySingletonID int32 = 1 //全局地图目录 Actor 唯一单例 ID

/*
MapDirectoryActor 唯一路由键
*/
type MapDirectoryActorID struct {
	SingletonID int32 //固定为 MapDirectorySingletonID
}

/*
功能: String 返回可读的 Actor 标识
*/
func (mapDirectoryActorID MapDirectoryActorID) String() string {
	return fmt.Sprintf("MapDirectoryActor(%d)", mapDirectoryActorID.SingletonID)
}
