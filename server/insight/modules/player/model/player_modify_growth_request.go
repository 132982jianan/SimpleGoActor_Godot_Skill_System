package model

/*
Insight 运维后台 MMO 玩家成长与英雄调参请求
*/
type PlayerModifyGrowthRequest struct {
	PlayerID          int64  `json:"playerId"`          //目标玩家 ID
	LevelDelta        int32  `json:"levelDelta"`        //等级增减量
	AttrPointsDelta   int32  `json:"attrPointsDelta"`   //属性点增减量
	TalentPointsDelta int32  `json:"talentPointsDelta"` //天赋点增减量
	SwitchHeroID      int32  `json:"switchHeroId"`      //可选切换英雄 ID（0 不变）
	TeleportMapID     int32  `json:"teleportMapId"`     //可选强制传送目标地图 ID（0 不变）
	Reason            string `json:"reason"`            //调整备注原因
}
