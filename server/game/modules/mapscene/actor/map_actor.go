package actor

import "simplegoactor/server/common/actor"

// MapActor 单个 MMO 地图或私人演武房的独占无锁 Actor（20Hz 权威驱动 GAS 与移动同步）
type MapActor = actor.Actor[MapActorID, *MapActorState]
