package model

import (
	"strconv"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
)

/*
玩家运行期包装模型（由 PlayerActor 独占维护，零互斥锁）
*/
type PlayerModel struct {
	Doc          *db.DbPlayer //MongoDB 持久化 MMO 主档文档指针
	SessionID    int64        //当前在线绑定的 WebSocket 会话 ID（0 表示离线）
	ActiveMapKey string       //当前已进入的本地 MapActor 路由键（未入图为空）
	Dirty        bool         //是否存在尚未落盘的脏字段
}

/*
功能: BuildPlayerBrief 构造面向客户端展示的 MMO PlayerBrief Protobuf 视图
*/
func (playerModel *PlayerModel) BuildPlayerBrief() *clientpb.PlayerBrief {
	if playerModel == nil || playerModel.Doc == nil {
		return nil
	}
	doc := playerModel.Doc
	return &clientpb.PlayerBrief{
		PlayerId:         doc.PlayerID,
		LoginType:        clientpb.LoginType(doc.LoginType),
		LoginName:        doc.LoginName,
		Nickname:         doc.Nickname,
		HeroId:           doc.HeroID,
		Level:            doc.Level,
		Exp:              doc.Exp,
		FreeAttrPoints:   doc.FreeAttrPoints,
		FreeTalentPoints: doc.FreeTalentPoints,
		CurrentMapId:     doc.CurrentMapID,
		CurrentMapKey:    doc.CurrentMapKey,
		PvpKills:         doc.PvpKills,
		PvpDeaths:        doc.PvpDeaths,
		MonsterKills:     doc.MonsterKills,
		ClientIp:         doc.ClientIP,
	}
}

/*
功能: BuildAllocatedAttrs 构造一级属性加点 Protobuf 结构
*/
func (playerModel *PlayerModel) BuildAllocatedAttrs() *clientpb.AllocatedAttrs {
	if playerModel == nil || playerModel.Doc == nil {
		return &clientpb.AllocatedAttrs{}
	}
	a := playerModel.Doc.AllocatedAttrs
	return &clientpb.AllocatedAttrs{
		Strength:     a.Strength,
		Intelligence: a.Intelligence,
		Agility:      a.Agility,
		Vitality:     a.Vitality,
	}
}

/*
功能: LearnedTalentsForHero 返回指定英雄已学习的天赋 ID 列表副本
*/
func (playerModel *PlayerModel) LearnedTalentsForHero(heroID int32) []int32 {
	if playerModel == nil || playerModel.Doc == nil || playerModel.Doc.HeroTalents == nil {
		return nil
	}
	src := playerModel.Doc.HeroTalents[strconv.Itoa(int(heroID))]
	if len(src) == 0 {
		return nil
	}
	out := make([]int32, len(src))
	copy(out, src)
	return out
}

/*
功能: SetLearnedTalentsForHero 更新指定英雄的天赋 ID 列表
*/
func (playerModel *PlayerModel) SetLearnedTalentsForHero(heroID int32, talents []int32) {
	if playerModel == nil || playerModel.Doc == nil {
		return
	}
	if playerModel.Doc.HeroTalents == nil {
		playerModel.Doc.HeroTalents = make(map[string][]int32)
	}
	playerModel.Doc.HeroTalents[strconv.Itoa(int(heroID))] = talents
	playerModel.Dirty = true
}
