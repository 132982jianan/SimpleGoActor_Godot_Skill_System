package actor

import "simplegoactor/server/center/modules/mapdir/model"

/*
MapDirectoryActor 独占内存状态（零互斥锁）
*/
type MapDirectoryActorState struct {
	Code2EntryMap map[string]*model.PrivateMapEntry //6 位房号 -> 活跃私人演武房元数据
}
