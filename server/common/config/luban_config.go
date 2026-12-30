package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"simplegoactor/server/common/di"
	"simplegoactor/server/common/xls"
	configdata "simplegoactor/server/config"
)

var (
	globalConfigSnapshot atomic.Pointer[xls.GlobalConfig]
	tablesSnapshot       atomic.Pointer[xls.Tables]
)

/*
功能: Global 返回当前已加载的 Luban GlobalConfig 只读快照
*/
func Global() *xls.GlobalConfig {
	snapshot := globalConfigSnapshot.Load()
	if snapshot == nil {
		panic("luban global config not loaded: call ConfigService.Load() during startup")
	}
	return snapshot
}

/*
功能: Tables 返回当前已加载的全部 13 张 MMO GAS Luban 策划配置表只读快照
*/
func Tables() *xls.Tables {
	snapshot := tablesSnapshot.Load()
	if snapshot == nil {
		panic("luban tables not loaded: call ConfigService.Load() during startup")
	}
	return snapshot
}

/*
全局 Luban 策划配置表加载与热重载服务（校验失败自动回滚保留旧快照）
*/
type ConfigService struct {
	appConfig *AppConfig  `inject:"optional"` //读取 deploy.yml 托管的策划表外挂目录 luban_json_dir
	mu        sync.Mutex                      //保护配置表热加载串行切换
	jsonDir   string                          //Luban 导出的 JSON 数值表磁盘目录路径
	tables    *xls.Tables                     //Luban 全量策划数值表聚合访问入口
}

/*
功能: NewConfigService 创建 Luban 策划配置服务
*/
func NewConfigService(jsonDir string) *ConfigService {
	return &ConfigService{jsonDir: jsonDir}
}

/*
功能: Name 返回服务名称
*/
func (configService *ConfigService) Name() string {
	return "ConfigService"
}

/*
功能: Order 返回最高基础设施启动优先级，确保 Luban 策划配置先于其他组件就绪
*/
func (configService *ConfigService) Order() int {
	return di.OrderConfig
}

/*
功能: Init 启动期加载并校验全套 MMO GAS Luban 配置表
*/
func (configService *ConfigService) Init() error {
	return configService.Load()
}

/*
功能: Start 配置服务已在 Init 阶段就绪
*/
func (configService *ConfigService) Start() error {
	return nil
}

/*
功能: Stop 配置服务无阻塞资源需要释放
*/
func (configService *ConfigService) Stop() error {
	return nil
}

/*
功能: Load 加载并交叉校验全套 13 张 MMO GAS Luban 配置表，成功后原子发布全局只读快照
*/
func (configService *ConfigService) Load() error {
	configService.mu.Lock()
	defer configService.mu.Unlock()

	tables, err := xls.NewTables(configService.loadTableJSON)
	if err != nil {
		return fmt.Errorf("load luban tables failed: %w", err)
	}
	if err := configService.validateTables(tables); err != nil {
		return fmt.Errorf("validate luban tables failed: %w", err)
	}

	globalCfg := tables.TbGlobalConfig.Get()
	configService.tables = tables
	tablesSnapshot.Store(tables)
	globalConfigSnapshot.Store(globalCfg)

	slog.Info("luban mmo gas config loaded",
		"birthMapId", globalCfg.BirthMapId,
		"heroes", len(tables.TbHeroConfig.GetDataList()),
		"abilities", len(tables.TbAbilityConfig.GetDataList()),
		"statuses", len(tables.TbStatusConfig.GetDataList()),
		"effects", len(tables.TbEffectConfig.GetDataList()),
		"projectiles", len(tables.TbProjectileConfig.GetDataList()),
		"magicFields", len(tables.TbMagicFieldConfig.GetDataList()),
		"talents", len(tables.TbTalentConfig.GetDataList()),
		"tags", len(tables.TbTagConfig.GetDataList()),
		"maps", len(tables.TbMapConfig.GetDataList()),
		"monsters", len(tables.TbMonsterConfig.GetDataList()),
	)
	return nil
}

/*
功能: Reload 热重载全套 Luban 策划表（校验失败时保留旧快照不变）
*/
func (configService *ConfigService) Reload() error {
	return configService.Load()
}

/*
功能: Tables 返回当前已加载的 Luban Tables 实例
*/
func (configService *ConfigService) Tables() *xls.Tables {
	configService.mu.Lock()
	defer configService.mu.Unlock()
	return configService.tables
}

/*
功能: loadTableJSON 从指定目录读取单个 Luban JSON 数值表文件并反序列化
*/
func (configService *ConfigService) loadTableJSON(tableName string) ([]map[string]interface{}, error) {
	fileName := tableName + ".json"
	rawBytes, source, err := configService.readTableBytes(fileName)
	if err != nil {
		return nil, err
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(rawBytes, &records); err != nil {
		return nil, fmt.Errorf("unmarshal luban json %s (%s) failed: %w", fileName, source, err)
	}
	return records, nil
}

/*
功能: readTableBytes 读取 Luban 配置表原始字节流用于解析加载
*/
func (configService *ConfigService) readTableBytes(fileName string) ([]byte, string, error) {
	candidates := make([]string, 0, 4)
	if configService.jsonDir != "" {
		candidates = append(candidates, filepath.Join(configService.jsonDir, fileName))
	}
	if configService.appConfig != nil && configService.appConfig.Deploy.LubanJSONDir != "" {
		candidates = append(candidates, filepath.Join(configService.appConfig.Deploy.LubanJSONDir, fileName))
	}
	candidates = append(candidates,
		filepath.Join("config", "json", fileName),
		filepath.Join("..", "config", "json", fileName),
	)

	for _, candidate := range candidates {
		if rawBytes, err := os.ReadFile(candidate); err == nil {
			return rawBytes, candidate, nil
		}
	}

	embeddedPath := "json/" + fileName
	rawBytes, err := configdata.EmbeddedJSONFS.ReadFile(embeddedPath)
	if err != nil {
		return nil, "", fmt.Errorf("luban json file %s not found on disk or embedded fs: %w", fileName, err)
	}
	return rawBytes, "embedded:" + embeddedPath, nil
}

/*
功能: validateTables 交叉校验全部 13 张 MMO GAS Luban 策划表的完整性与引用一致性（启动与热更 fail-fast）
*/
func (configService *ConfigService) validateTables(tables *xls.Tables) error {
	if tables == nil || tables.TbGlobalConfig == nil {
		return fmt.Errorf("tables or TbGlobalConfig is nil")
	}
	globalCfg := tables.TbGlobalConfig.Get()
	if globalCfg == nil {
		return fmt.Errorf("GlobalConfig is nil")
	}
	if globalCfg.MapTickMs <= 0 || globalCfg.PlayerSaveIntervalSec <= 0 || globalCfg.WsReadTimeoutSec <= 0 || globalCfg.WsWriteTimeoutSec <= 0 || globalCfg.RpcCallTimeoutSec <= 0 {
		return fmt.Errorf("invalid timeout/tick values in GlobalConfig")
	}
	if tables.TbMapConfig.Get(globalCfg.BirthMapId) == nil {
		return fmt.Errorf("birthMapId %d not found in MapConfig", globalCfg.BirthMapId)
	}

	// 1. 校验层级 Tag 引用完整性与无循环继承
	for _, tagCfg := range tables.TbTagConfig.GetDataList() {
		if tagCfg.ParentTagId != "" && tables.TbTagConfig.Get(tagCfg.ParentTagId) == nil {
			return fmt.Errorf("tag %s references unknown parentTagId %s", tagCfg.Id, tagCfg.ParentTagId)
		}
		visited := map[string]bool{tagCfg.Id: true}
		curr := tagCfg.ParentTagId
		for curr != "" {
			if visited[curr] {
				return fmt.Errorf("cyclic tag inheritance detected at %s", tagCfg.Id)
			}
			visited[curr] = true
			parent := tables.TbTagConfig.Get(curr)
			if parent == nil {
				break
			}
			curr = parent.ParentTagId
		}
	}

	// 2. 校验 6 大英雄与初始技能/天赋引用
	if len(tables.TbHeroConfig.GetDataList()) < 6 {
		return fmt.Errorf("expected at least 6 heroes in HeroConfig, got %d", len(tables.TbHeroConfig.GetDataList()))
	}
	for _, heroCfg := range tables.TbHeroConfig.GetDataList() {
		if len(heroCfg.AbilityIds) != 6 {
			return fmt.Errorf("hero %d (%s) must have 6 abilities, got %d", heroCfg.Id, heroCfg.Name, len(heroCfg.AbilityIds))
		}
		for _, abID := range heroCfg.AbilityIds {
			if tables.TbAbilityConfig.Get(abID) == nil {
				return fmt.Errorf("hero %d references unknown ability %d", heroCfg.Id, abID)
			}
		}
		for _, talID := range heroCfg.TalentIds {
			if tables.TbTalentConfig.Get(talID) == nil {
				return fmt.Errorf("hero %d references unknown talent %d", heroCfg.Id, talID)
			}
		}
	}

	// 3. 校验技能引用的 Effect / Status / Projectile / MagicField
	for _, abCfg := range tables.TbAbilityConfig.GetDataList() {
		for _, effID := range abCfg.SelfEffectIds {
			if tables.TbEffectConfig.Get(effID) == nil {
				return fmt.Errorf("ability %d references unknown selfEffect %d", abCfg.Id, effID)
			}
		}
		for _, effID := range abCfg.TargetEffectIds {
			if tables.TbEffectConfig.Get(effID) == nil {
				return fmt.Errorf("ability %d references unknown targetEffect %d", abCfg.Id, effID)
			}
		}
		for _, effID := range abCfg.ComboStepEffects {
			if tables.TbEffectConfig.Get(effID) == nil {
				return fmt.Errorf("ability %d references unknown comboStepEffect %d", abCfg.Id, effID)
			}
		}
		for _, stID := range abCfg.ToggleStatusIds {
			if tables.TbStatusConfig.Get(stID) == nil {
				return fmt.Errorf("ability %d references unknown toggleStatus %d", abCfg.Id, stID)
			}
		}
		for _, stID := range abCfg.PassiveStatusIds {
			if tables.TbStatusConfig.Get(stID) == nil {
				return fmt.Errorf("ability %d references unknown passiveStatus %d", abCfg.Id, stID)
			}
		}
		if abCfg.ProjectileId > 0 && tables.TbProjectileConfig.Get(abCfg.ProjectileId) == nil {
			return fmt.Errorf("ability %d references unknown projectile %d", abCfg.Id, abCfg.ProjectileId)
		}
		if abCfg.MagicFieldId > 0 && tables.TbMagicFieldConfig.Get(abCfg.MagicFieldId) == nil {
			return fmt.Errorf("ability %d references unknown magicField %d", abCfg.Id, abCfg.MagicFieldId)
		}
	}

	return nil
}
