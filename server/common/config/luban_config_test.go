package config

import "testing"

/*
功能: TestLoadLubanMMOGASTables 验证全部 13 张 MMO GAS Luban 策划表加载与交叉引用强校验通过
*/
func TestLoadLubanMMOGASTables(t *testing.T) {
	configService := NewConfigService("")
	if err := configService.Load(); err != nil {
		t.Fatalf("load mmo gas luban tables failed: %v", err)
	}
	globalCfg := Global()
	if globalCfg.BirthMapId != 1001 || globalCfg.MapTickMs != 50 || globalCfg.MaxLevel != 30 {
		t.Fatalf("unexpected global config: birthMap=%d tick=%d maxLv=%d", globalCfg.BirthMapId, globalCfg.MapTickMs, globalCfg.MaxLevel)
	}
	tables := Tables()
	if len(tables.TbHeroConfig.GetDataList()) != 6 {
		t.Fatalf("expected 6 heroes, got %d", len(tables.TbHeroConfig.GetDataList()))
	}
	if len(tables.TbAbilityConfig.GetDataList()) < 40 {
		t.Fatalf("expected >= 40 abilities (36 hero + evolved + monster), got %d", len(tables.TbAbilityConfig.GetDataList()))
	}
	if len(tables.TbTalentConfig.GetDataList()) != 18 {
		t.Fatalf("expected 18 talents, got %d", len(tables.TbTalentConfig.GetDataList()))
	}
	if len(tables.TbMapConfig.GetDataList()) != 4 {
		t.Fatalf("expected 4 maps, got %d", len(tables.TbMapConfig.GetDataList()))
	}
}
