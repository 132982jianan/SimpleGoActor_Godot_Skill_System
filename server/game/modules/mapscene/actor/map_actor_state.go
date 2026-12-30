package actor

import "simplegoactor/server/game/modules/mapscene/engine"

/*
MapActor 独占内存状态（单 goroutine 串行访问，零互斥锁）
*/
type MapActorState struct {
	Engine        *engine.MapWorldEngine //权威世界与 GAS 战斗引擎实例
	TickerStarted bool                   //是否已启动 20Hz 定时 Tick 协程
	IsPrivate     bool                   //是否私人演武试炼房
	RoomCode      string                 //私人房 6 位房号（公共图为空）
	RoomTitle     string                 //房间标题
	CreatorID     int64                  //私人房房主 ID
	CreatedAtMs   int64                  //实例创建时间戳
}
