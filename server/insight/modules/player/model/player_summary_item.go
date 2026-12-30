package model

/*
Insight 运维后台 MMO 英雄角色档案摘要视图
*/
type PlayerSummaryItem struct {
	PlayerID         int64  `json:"playerId"`         //玩家数字 ID
	AccountKey       string `json:"accountKey"`       //全局账号主键
	LoginType        int32  `json:"loginType"`        //登录类型（1=Debug 2=Wx）
	LoginName        string `json:"loginName"`        //账号名
	Nickname         string `json:"nickname"`         //角色昵称
	HeroID           int32  `json:"heroId"`           //当前出战英雄 ID（1..6）
	Level            int32  `json:"level"`            //当前等级
	Exp              int64  `json:"exp"`              //当前经验
	FreeAttrPoints   int32  `json:"freeAttrPoints"`   //剩余属性点
	FreeTalentPoints int32  `json:"freeTalentPoints"` //剩余天赋点
	CurrentMapID     int32  `json:"currentMapId"`     //当前所在地图 ID
	CurrentMapKey    string `json:"currentMapKey"`    //当前所在 MapActor 键
	PvpKills         int32  `json:"pvpKills"`         //PVP 击杀数
	MonsterKills     int32  `json:"monsterKills"`     //击杀野怪数
	Online           bool   `json:"online"`           //当前是否在线
	GameNodeID       int32  `json:"gameNodeId"`       //在线所在同构 Game/Cross 节点槽位 ID
	ClientIP         string `json:"clientIp"`         //最近登录 IP
	UpdatedAt        int64  `json:"updatedAt"`        //最近更新时间戳（毫秒）
}
