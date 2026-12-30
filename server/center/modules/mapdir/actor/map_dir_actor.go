package actor

import "simplegoactor/server/common/actor"

// MapDirectoryActor 全局唯一私人演武房目录路由 Actor
type MapDirectoryActor = actor.Actor[MapDirectoryActorID, *MapDirectoryActorState]
