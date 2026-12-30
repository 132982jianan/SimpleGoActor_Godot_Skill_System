package attribute

// ModifierOp 属性修改器运算类型（对标老李 GAS Add / Mul / Override）
type ModifierOp string

const (
	ModifierOpAdd      ModifierOp = "ADD"      //加法固定值修正
	ModifierOpMul      ModifierOp = "MUL"      //千分比乘法修正（如 250 = +25%）
	ModifierOpOverride ModifierOp = "OVERRIDE" //强制覆写最终值
)

/*
GAS 属性修饰器实例（强绑定 SourceID，Status/Talent/装备移除时自动按 SourceID 精确回滚）
*/
type AttributeModifier struct {
	AttrID   string     //目标属性键（如 strength / phy_attack / move_speed / defense / cdr_pct）
	Op       ModifierOp //运算类型（ADD / MUL / OVERRIDE）
	Value    float64    //数值（ADD 为固定值，MUL 为千分比 1000=100%）
	SourceID string     //来源唯一键（如 "status:102" / "talent:1001"）
	Label    string     //可读来源说明（供 GAS 调试面板展示）
}
