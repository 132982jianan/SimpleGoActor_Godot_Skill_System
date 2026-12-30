package mongo

import (
	"fmt"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/etcd"
)

const (
	// 层 1：MMO 全服业务库 simplegoactor_mmo 集合名
	CollectionAccount     = "db_account"      //全局账号凭证主档集合（LoginType + LoginName）
	CollectionPlayer      = "db_player"       //全服 MMO 角色档案、英雄等级、天赋与持久化长效 Buff 集合
	CollectionIDSeq       = "db_id_seq"       //全局分布式原子发号器序列集合
	CollectionGlobalClock = "db_global_clock" //全集群分布式逻辑时钟偏移量持久化集合
	CollectionGmBulletin  = "db_gm_bulletin"  //登录公告与跑马灯配置集合
	CollectionGmBlock     = "db_gm_block"     //账号/角色/IP 封禁与禁言全局集合
	CollectionGmWhitelist = "db_gm_whitelist" //维护期放行白名单全局集合

	// 层 2：运维后台独占库 simplegoactor_insight 集合名
	CollectionGmUser         = "db_gm_user"          //GM 后台账号主档集合
	CollectionGmSession      = "db_gm_session"       //GM 后台在线会话吊销表集合
	CollectionGmOperationLog = "db_gm_operation_log" //GM 后台关键操作审计日志集合
	CollectionCfgNamespace   = "db_cfg_namespace"    //配置中心命名空间主档集合
	CollectionCfgItem        = "db_cfg_item"         //配置中心配置项元数据集合
	CollectionCfgHistory     = "db_cfg_history"      //配置中心完整发布历史快照集合
)

/*
全局两层严格逻辑分库集合注册表（simplegoactor_mmo + simplegoactor_insight）
按当前进程 NodeKind 仅挂载有权访问的集合句柄，从代码层严格隔离节点权限。
*/
type DbRegistry struct {
	// 层 1：simplegoactor_mmo（全局 MMO 业务库）
	DbAccount     *DbCollection[string, db.DbAccount]     //全局账号集合句柄
	DbPlayer      *DbCollection[int64, db.DbPlayer]       //全服玩家主档集合句柄
	DbIdSeq       *DbCollection[string, db.DbIdSeq]       //全局分布式原子发号集合句柄
	DbGlobalClock *DbCollection[string, db.DbGlobalClock] //分布式逻辑时钟偏移集合句柄
	DbGmBulletin  *DbCollection[int64, db.DbGmBulletin]   //全局公告配置集合句柄
	DbGmBlock     *DbCollection[int64, db.DbGmBlock]      //全局封禁记录集合句柄
	DbGmWhitelist *DbCollection[int64, db.DbGmWhitelist]  //全局白名单集合句柄

	// 层 2：simplegoactor_insight（仅 insight 运维节点挂载）
	DbGmUser         *DbCollection[string, db.DbGmUser]       //GM 后台账号集合句柄
	DbGmSession      *DbCollection[string, db.DbGmSession]    //GM 后台在线会话集合句柄
	DbGmOperationLog *DbCollection[int64, db.DbGmOperationLog] //GM 后台操作审计日志集合句柄
	DbCfgNamespace   *DbCollection[string, db.DbCfgNamespace] //配置中心命名空间集合句柄
	DbCfgItem        *DbCollection[string, db.DbCfgItem]      //配置中心配置项元数据集合句柄
	DbCfgHistory     *DbCollection[int64, db.DbCfgHistory]    //配置中心发布历史快照集合句柄
}

// Db 全局 MongoDB 集合单例，在 MongoService.Init 阶段按节点角色完成分库挂载
var Db = &DbRegistry{}

/*
功能: initScopedCollections 按当前节点类型严格绑定授权的 MongoDB 两层逻辑分库集合句柄与索引
*/
func (dbRegistry *DbRegistry) initScopedCollections(
	nodeKind etcd.NodeKind,
	mmoDB *mongodriver.Database,
	insightDB *mongodriver.Database,
) error {
	*dbRegistry = DbRegistry{}
	if mmoDB == nil {
		return fmt.Errorf("mmo database handle is nil")
	}

	// 1. 挂载全节点共用的发号表，并按 4 类节点职责最小权限开放业务库集合
	Db.DbIdSeq = NewDbCollection[string, db.DbIdSeq](mmoDB, CollectionIDSeq)
	switch nodeKind {
	case etcd.NodeKindPortal:
		Db.DbAccount = NewDbCollection[string, db.DbAccount](mmoDB, CollectionAccount)
		Db.DbGmBulletin = NewDbCollection[int64, db.DbGmBulletin](mmoDB, CollectionGmBulletin)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](mmoDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](mmoDB, CollectionGmWhitelist)

	case etcd.NodeKindGame:
		Db.DbAccount = NewDbCollection[string, db.DbAccount](mmoDB, CollectionAccount)
		Db.DbPlayer = NewDbCollection[int64, db.DbPlayer](mmoDB, CollectionPlayer)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](mmoDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](mmoDB, CollectionGmWhitelist)

		dbAccount := Schema[db.DbAccount]()
		if err := Db.DbAccount.CreateUniqueIndex("uniq_login_type_name", SortBy(
			Asc(dbAccount, &dbAccount.LoginType),
			Asc(dbAccount, &dbAccount.LoginName),
		)); err != nil {
			return err
		}
		dbPlayer := Schema[db.DbPlayer]()
		if err := Db.DbPlayer.CreateUniqueIndex("uniq_player_account_key", SortBy(
			Asc(dbPlayer, &dbPlayer.AccountKey),
		)); err != nil {
			return err
		}

	case etcd.NodeKindCenter:
		Db.DbGlobalClock = NewDbCollection[string, db.DbGlobalClock](mmoDB, CollectionGlobalClock)

	case etcd.NodeKindInsight:
		Db.DbAccount = NewDbCollection[string, db.DbAccount](mmoDB, CollectionAccount)
		Db.DbPlayer = NewDbCollection[int64, db.DbPlayer](mmoDB, CollectionPlayer)
		Db.DbGlobalClock = NewDbCollection[string, db.DbGlobalClock](mmoDB, CollectionGlobalClock)
		Db.DbGmBulletin = NewDbCollection[int64, db.DbGmBulletin](mmoDB, CollectionGmBulletin)
		Db.DbGmBlock = NewDbCollection[int64, db.DbGmBlock](mmoDB, CollectionGmBlock)
		Db.DbGmWhitelist = NewDbCollection[int64, db.DbGmWhitelist](mmoDB, CollectionGmWhitelist)

		dbGmBulletin := Schema[db.DbGmBulletin]()
		if err := Db.DbGmBulletin.CreateIndex("idx_bulletin_type_weight", SortBy(
			Asc(dbGmBulletin, &dbGmBulletin.Type),
			Desc(dbGmBulletin, &dbGmBulletin.Weight),
			Desc(dbGmBulletin, &dbGmBulletin.BeginTime),
		)); err != nil {
			return err
		}
		dbGmBlock := Schema[db.DbGmBlock]()
		if err := Db.DbGmBlock.CreateIndex("idx_block_target_active", SortBy(
			Asc(dbGmBlock, &dbGmBlock.TargetType),
			Asc(dbGmBlock, &dbGmBlock.TargetValue),
			Asc(dbGmBlock, &dbGmBlock.BlockType),
			Asc(dbGmBlock, &dbGmBlock.Removed),
		)); err != nil {
			return err
		}
		if err := Db.DbGmBlock.CreateIndex("idx_block_created", SortBy(
			Desc(dbGmBlock, &dbGmBlock.CreatedAt),
		)); err != nil {
			return err
		}
		dbGmWhitelist := Schema[db.DbGmWhitelist]()
		if err := Db.DbGmWhitelist.CreateUniqueIndex("uniq_whitelist_target", SortBy(
			Asc(dbGmWhitelist, &dbGmWhitelist.TargetType),
			Asc(dbGmWhitelist, &dbGmWhitelist.TargetValue),
		)); err != nil {
			return err
		}
	}

	// 2. 挂载运维后台独占库 simplegoactor_insight（仅 insight 节点独占读写）
	if nodeKind == etcd.NodeKindInsight {
		if insightDB == nil {
			return fmt.Errorf("insight database handle is nil")
		}
		Db.DbGmUser = NewDbCollection[string, db.DbGmUser](insightDB, CollectionGmUser)
		Db.DbGmSession = NewDbCollection[string, db.DbGmSession](insightDB, CollectionGmSession)
		Db.DbGmOperationLog = NewDbCollection[int64, db.DbGmOperationLog](insightDB, CollectionGmOperationLog)
		Db.DbCfgNamespace = NewDbCollection[string, db.DbCfgNamespace](insightDB, CollectionCfgNamespace)
		Db.DbCfgItem = NewDbCollection[string, db.DbCfgItem](insightDB, CollectionCfgItem)
		Db.DbCfgHistory = NewDbCollection[int64, db.DbCfgHistory](insightDB, CollectionCfgHistory)

		dbGmSession := Schema[db.DbGmSession]()
		dbGmOperationLog := Schema[db.DbGmOperationLog]()
		dbCfgItem := Schema[db.DbCfgItem]()
		dbCfgHistory := Schema[db.DbCfgHistory]()
		if err := Db.DbGmSession.CreateIndex("idx_gm_session_user", SortBy(
			Asc(dbGmSession, &dbGmSession.Username),
		)); err != nil {
			return err
		}
		if err := Db.DbGmSession.CreateIndex("idx_gm_session_expires", SortBy(
			Asc(dbGmSession, &dbGmSession.ExpiresAt),
		)); err != nil {
			return err
		}
		if err := Db.DbGmOperationLog.CreateIndex("idx_gm_audit_created", SortBy(
			Desc(dbGmOperationLog, &dbGmOperationLog.CreatedAt),
		)); err != nil {
			return err
		}
		if err := Db.DbGmOperationLog.CreateIndex("idx_gm_audit_module_created", SortBy(
			Asc(dbGmOperationLog, &dbGmOperationLog.Module),
			Desc(dbGmOperationLog, &dbGmOperationLog.CreatedAt),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgItem.CreateIndex("idx_ns_group_dataid", SortBy(
			Asc(dbCfgItem, &dbCfgItem.Namespace),
			Asc(dbCfgItem, &dbCfgItem.Group),
			Asc(dbCfgItem, &dbCfgItem.DataID),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgHistory.CreateIndex("idx_cfg_hist_lookup", SortBy(
			Asc(dbCfgHistory, &dbCfgHistory.Namespace),
			Asc(dbCfgHistory, &dbCfgHistory.Group),
			Asc(dbCfgHistory, &dbCfgHistory.DataID),
			Desc(dbCfgHistory, &dbCfgHistory.Version),
		)); err != nil {
			return err
		}
		if err := Db.DbCfgHistory.CreateIndex("idx_cfg_hist_created", SortBy(
			Desc(dbCfgHistory, &dbCfgHistory.CreatedAt),
		)); err != nil {
			return err
		}
	}

	return nil
}
