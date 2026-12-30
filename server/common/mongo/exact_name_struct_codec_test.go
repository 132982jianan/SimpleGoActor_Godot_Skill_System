package mongo

import (
	"bytes"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/mmo"
)

/*
功能: marshalWithExactRegistry 使用项目自定义 ExactNameStructCodec Registry 序列化文档为 BSON 字节流
*/
func marshalWithExactRegistry(t *testing.T, value any) []byte {
	t.Helper()
	var buf bytes.Buffer
	valueWriter := bson.NewDocumentWriter(&buf)
	encoder := bson.NewEncoder(valueWriter)
	encoder.SetRegistry(NewBSONRegistry())
	if err := encoder.Encode(value); err != nil {
		t.Fatalf("encode %T failed: %v", value, err)
	}
	return buf.Bytes()
}

/*
功能: unmarshalWithExactRegistry 使用项目自定义 ExactNameStructCodec Registry 反序列化 BSON 字节流
*/
func unmarshalWithExactRegistry(t *testing.T, raw []byte, target any) {
	t.Helper()
	valueReader := bson.NewDocumentReader(bytes.NewReader(raw))
	decoder := bson.NewDecoder(valueReader)
	decoder.SetRegistry(NewBSONRegistry())
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode %T failed: %v", target, err)
	}
}

/*
功能: TestExactNameStructCodecRoundTrip 验证 MMO 数据库结构体及其子文档按 Go 原字段名（仅主键为 _id）编解码且可无损还原
*/
func TestExactNameStructCodecRoundTrip(t *testing.T) {
	// 1. 验证 DbAccount 的 BSON 键名与往返还原
	sourceAccount := db.DbAccount{
		AccountKey:  "1:alice",
		LoginType:   1,
		LoginName:   "alice",
		PlayerID:    100001,
		LastLoginAt: 1700000000000,
		LastLoginIP: "127.0.0.1",
		CreatedAt:   1699999000000,
		UpdatedAt:   1700000001000,
	}

	rawAccount := marshalWithExactRegistry(t, sourceAccount)

	var rawMap bson.M
	if err := bson.Unmarshal(rawAccount, &rawMap); err != nil {
		t.Fatalf("unmarshal raw bson.M failed: %v", err)
	}
	if rawMap["_id"] != "1:alice" {
		t.Fatalf("expected _id=1:alice, got %v", rawMap["_id"])
	}
	if rawMap["PlayerID"] != int64(100001) {
		t.Fatalf("expected PlayerID=100001, got %v", rawMap["PlayerID"])
	}
	if _, hasSnake := rawMap["player_id"]; hasSnake {
		t.Fatalf("unexpected snake_case key player_id in %+v", rawMap)
	}

	var decodedAccount db.DbAccount
	unmarshalWithExactRegistry(t, rawAccount, &decodedAccount)
	if !reflect.DeepEqual(sourceAccount, decodedAccount) {
		t.Fatalf("account round-trip mismatch:\ngot:  %+v\nwant: %+v", decodedAccount, sourceAccount)
	}

	// 2. 验证复杂嵌套结构体 DbPlayer（含自由加点与持久化 GAS Status）往返一致
	sourcePlayer := db.DbPlayer{
		PlayerID:         100001,
		AccountKey:       "1:alice",
		LoginType:        1,
		LoginName:        "alice",
		Nickname:         "炽焰大魔导师",
		HeroID:           2,
		Level:            5,
		Exp:              240,
		FreeAttrPoints:   8,
		FreeTalentPoints: 2,
		AllocatedAttrs: mmo.AllocatedAttrs{
			Strength:     2,
			Intelligence: 12,
			Agility:      4,
			Vitality:     3,
		},
		HeroTalents: map[string][]int32{
			"2": {2001, 2002},
		},
		CurrentMapID:  1001,
		CurrentMapKey: "pub:1001",
		PosX:          800,
		PosY:          500,
		PvpKills:      7,
		PvpDeaths:     2,
		MonsterKills:  35,
		SavedStatuses: []mmo.SavedStatus{
			{
				StatusID:       1001,
				Stacks:         3,
				RemainMs:       4500,
				ExpireAtMs:     1700000004500,
				SourcePlayerID: 100001,
			},
		},
	}
	rawPlayer := marshalWithExactRegistry(t, sourcePlayer)
	var decodedPlayer db.DbPlayer
	unmarshalWithExactRegistry(t, rawPlayer, &decodedPlayer)
	if !reflect.DeepEqual(sourcePlayer, decodedPlayer) {
		t.Fatalf("player round-trip mismatch:\ngot:  %+v\nwant: %+v", decodedPlayer, sourcePlayer)
	}
}

/*
功能: TestQueryBuilderDSL 验证基于结构体字段指针偏移的强类型查询、更新、数组路径与排序构造器
*/
func TestQueryBuilderDSL(t *testing.T) {
	dbPlayer := Schema[db.DbPlayer]()
	savedStatus := Schema[mmo.SavedStatus]()

	// 1. 验证 And + EqElem 过滤条件
	filter := And(
		Eq(dbPlayer, &dbPlayer.CurrentMapID, int32(1001)),
		EqElem(dbPlayer, &dbPlayer.SavedStatuses, savedStatus, &savedStatus.StatusID, int32(1001)),
	)
	wantFilter := bson.D{
		{Key: "CurrentMapID", Value: int32(1001)},
		{Key: "SavedStatuses.StatusID", Value: int32(1001)},
	}
	if !reflect.DeepEqual(filter.Doc, wantFilter) {
		t.Fatalf("filter mismatch: got %+v, want %+v", filter.Doc, wantFilter)
	}

	// 2. 验证 Set + AssignPos 更新语句
	update := Set(
		AssignPos(dbPlayer, &dbPlayer.SavedStatuses, savedStatus, &savedStatus.Stacks, int32(5)),
		Assign(dbPlayer, &dbPlayer.Level, int32(10)),
	)
	wantUpdate := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "SavedStatuses.$.Stacks", Value: int32(5)},
			{Key: "Level", Value: int32(10)},
		}},
	}
	if !reflect.DeepEqual(update.Doc, wantUpdate) {
		t.Fatalf("update mismatch: got %+v, want %+v", update.Doc, wantUpdate)
	}

	// 3. 验证嵌套子结构体字段指针（如 &dbPlayer.AllocatedAttrs.Intelligence -> AllocatedAttrs.Intelligence）
	nestedFilter := Eq(dbPlayer, &dbPlayer.AllocatedAttrs.Intelligence, int32(12))
	wantNested := bson.D{{Key: "AllocatedAttrs.Intelligence", Value: int32(12)}}
	if !reflect.DeepEqual(nestedFilter.Doc, wantNested) {
		t.Fatalf("nested filter mismatch: got %+v, want %+v", nestedFilter.Doc, wantNested)
	}

	// 4. 验证同字段范围条件自动升级为 $and
	rangeFilter := And(
		Gte(dbPlayer, &dbPlayer.Level, int32(5)),
		Lte(dbPlayer, &dbPlayer.Level, int32(20)),
	)
	if len(rangeFilter.Doc) != 1 || rangeFilter.Doc[0].Key != "$and" {
		t.Fatalf("expected conflict range filter to wrap in $and, got %+v", rangeFilter.Doc)
	}

	// 5. 验证 SortBy 排序键
	sortSpec := SortBy(
		Asc(dbPlayer, &dbPlayer.HeroID),
		Desc(dbPlayer, &dbPlayer.Level),
	)
	wantSort := bson.D{
		{Key: "HeroID", Value: int32(1)},
		{Key: "Level", Value: int32(-1)},
	}
	if !reflect.DeepEqual(sortSpec.Doc, wantSort) {
		t.Fatalf("sort mismatch: got %+v, want %+v", sortSpec.Doc, wantSort)
	}
}
