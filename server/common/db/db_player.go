package db

import "simplegoactor/server/common/db/mmo"

/*
MMO 英雄角色主档文档（位于 simplegoactor_mmo.db_player，全服同构共享）
*/
type DbPlayer struct {
	PlayerID         int64              `bson:"_id"` //玩家全局唯一数字 ID（100001 起）
	AccountKey       string             //所属全局账号主键（"{loginType}:{loginName}"）
	LoginType        int32              //登录类型（1=LoginDebug，2=LoginWx）
	LoginName        string             //登录账号名
	Nickname         string             //角色昵称（UTF-8 原文）
	HeroID           int32              //当前出战英雄职业 ID（1..6）
	Level            int32              //角色等级（1..30）
	Exp              int64              //当前等级经验值
	FreeAttrPoints   int32              //剩余未分配属性点
	AllocatedAttrs   mmo.AllocatedAttrs //已分配一级属性点明细
	FreeTalentPoints int32              //剩余未分配天赋点
	HeroTalents      map[string][]int32 //按英雄 ID 字符串分组存储的已解锁天赋列表（如 "1": [1001,1002]）
	CurrentMapID     int32              //当前所在地图模板 ID（1001~1004）
	CurrentMapKey    string             //当前所在 MapActor 唯一键（公共图如 "pub:1001:1"，私人房为 6 位房号）
	PosX             float32            //最近记录的地图坐标 X
	PosY             float32            //最近记录的地图坐标 Y
	SavedStatuses    []mmo.SavedStatus  //持久化长效 GAS Status 快照（切图/跨服/重登自动恢复）
	PvpKills         int32              //累计 PVP 击杀数
	PvpDeaths        int32              //累计阵亡数
	MonsterKills     int32              //累计击杀野怪数
	ClientIP         string             //最近登录 IP
	CreatedAt        int64              //创角时间戳（毫秒）
	UpdatedAt        int64              //最近更新时间戳（毫秒）
}
