# MMO 多英雄 GAS 技能系统 — 13 张 Excel 配置表与 36+ 技能配置实战指南

本项目的战斗技能引擎（对标「老李技能系统 GAS」）实现 **100% Excel 数据驱动**，服务端（`server/game/modules/gas`）与前端（`client/`）代码中**没有任何 `switch(abilityId)` 技能硬编码**。全部 6 大英雄 × 6 技能（36 英雄技能 + 1 天赋进化技能 `199` + 5 野怪技能 = **42 个技能**）、28 种状态、88 个原子效果、7 种投射物、6 种魔法场/陷阱、18 个天赋修饰器、28 个层级标签、4 张 MMO 地图（含跨服地图）与 4 种野怪/首领均由 `excel/Excels/*.xlsx` 经 **Luban 4.11.0** 一键导出。

---

## 一、13 张 Excel 配置表总览与外键关联拓扑

```mermaid
flowchart LR
  Hero["HeroConfig.xlsx\n(6英雄基础属性)"] -->|abilityIds| Ability["AbilityConfig.xlsx\n(42技能原型/耗时/射程/预览)"]
  Hero -->|talentIds| Talent["TalentConfig.xlsx\n(18天赋修饰器)"]
  HeroLevel["HeroLevelConfig.xlsx\n(1-30级成长倍率)"] -.-> Hero

  Ability -->|selfEffectIds / targetEffectIds / comboStepEffects| Effect["EffectConfig.xlsx\n(88原子效果/连携/子效果)"]
  Ability -->|toggleStatusIds / passiveStatusIds| Status["StatusConfig.xlsx\n(28 Buff/Debuff/控制/被动)"]
  Ability -->|projectileId| Proj["ProjectileConfig.xlsx\n(7直线/追踪/穿透/弹射弹道)"]
  Ability -->|magicFieldId| Field["MagicFieldConfig.xlsx\n(6周期法阵/进出光环/触发陷阱)"]

  Proj -->|payloadEffectIds / payloadStatusIds| Effect
  Field -->|payloadEffectIds / payloadStatusIds| Effect
  Status -->|apply / remove / periodic / eventEffectIds| Effect
  Status -->|tags| Tag["TagConfig.xlsx\n(28层级标签:继承+互斥)"]
  Effect -->|targetRequiredTags / targetBlockedTags| Tag
  Effect -->|subEffectIds| Effect

  Map["MapConfig.xlsx\n(4张地图/障碍墙/跨服传送阵)"] -->|monsterSpawns| Monster["MonsterConfig.xlsx\n(4种野怪与炎魔首领)"]
  Monster -->|abilityIds| Ability
```

| 序号 | Excel 文件名 | Luban 表名 | 记录数 | 核心职责 |
| :---: | --- | --- | :---: | --- |
| 1 | `GlobalConfig.xlsx` | `TbGlobalConfig` | 1（竖表） | 出生地图 `1001`、坐标、初始属性点/天赋点、20Hz 心跳 `50ms`、复活时长、暴击倍率 |
| 2 | `RandomNameConfig.xlsx` | `TbRandomNameConfig` | 64 | 创角与 AI 英雄随机昵称前缀/后缀词库 |
| 3 | `TagConfig.xlsx` | `TbTagConfig` | 28 | GAS 层级标签树：`parentTagId` 继承链 + `mutuallyExclusiveTags` 互斥自动驱散 |
| 4 | `HeroConfig.xlsx` | `TbHeroConfig` | 6 | 6 大英雄基础四维（力量/智力/敏捷/耐力）、移速、主题色、6 技能与 3 天赋绑定 |
| 5 | `HeroLevelConfig.xlsx` | `TbHeroLevelConfig` | 30 | Lv.1~30 升级经验、属性点/天赋点奖励、GAS `ScalableValue` 成长千分比曲线 |
| 6 | `AbilityConfig.xlsx` | `TbAbilityConfig` | 42 | 技能原型（`ACTIVE/COMBO/PROJECTILE/TOGGLE/SACRIFICE/PASSIVE`）、CD/充能/耗蓝耗血/前摇后摇/预览形状/挂接效果与载具 |
| 7 | `StatusConfig.xlsx` | `TbStatusConfig` | 28 | Buff/Debuff/Control/Aura/Passive、4 种叠加策略、优先级、`isSave` 跨图/跨服持久化、周期效果与 `EventBus` 事件监听 |
| 8 | `EffectConfig.xlsx` | `TbEffectConfig` | 88 | 原子效果管线：`DAMAGE/HEAL/APPLY_STATUS/REMOVE_STATUS_BY_TAG/STATUS_TRANSFORM/STAT_MOD/ADD_SHIELD/DASH/KNOCKBACK/PULL/TAUNT/SPAWN_FIELD/AURA_PULSE/REDUCE_CD/DAMAGE_REDUCE/REFLECT_DAMAGE/RESTORE_MANA` |
| 9 | `ProjectileConfig.xlsx` | `TbProjectileConfig` | 7 | 载体-弹头分离：运动策略（`LINEAR/HOMING`）、穿透（`piercing/maxPierceCount`）、撞击策略（`SINGLE/AOE/CHAIN` 链式弹射）与携带弹头 |
| 10 | `MagicFieldConfig.xlsx` | `TbMagicFieldConfig` | 6 | 区域载具：`PERIODIC`（火海/法阵）、`ENTER_EXIT`（暗影烟雾阵进挂出删）、`TRAP_ONCE`（预热陷阱踩中引爆） |
| 11 | `TalentConfig.xlsx` | `TbTalentConfig` | 18 | GAS 天赋修饰器：`ATTRIBUTE`（改属性）、`EFFECT`（改技能伤害/CD）、`PROJECTILE_PAYLOAD`（动态追加投射物弹头）、`REPLACE_ABILITY`（技能进化替换） |
| 12 | `MapConfig.xlsx` | `TbMapConfig` | 4 | 地图尺寸、**`isCross` 本服/跨服归属标识**、`allowPvp`、`walls` 障碍墙、`portals` 传送阵、`monsterSpawns` 刷怪点 |
| 13 | `MonsterConfig.xlsx` | `TbMonsterConfig` | 4 | 野外怪物与精英首领基础属性、仇恨/攻击半径、经验奖励与挂载的 GAS 技能 ID（复用同一套 GAS 引擎） |

---

## 二、核心配置机制详解（照着配就能组合出任意新技能）

### 1. `AbilityConfig.xlsx` 技能 6 大原型（`archetype` 列）
| 原型值 | 服务端行为树 / Feature 装配逻辑 | 典型示例 |
| --- | --- | --- |
| `ACTIVE` | 标准 `Cast` 前摇 → 执行 `selfEffectIds` / `targetEffectIds` / 生成 `magicFieldId` → 后摇 | `102 野蛮跳斩`、`204 冰霜新星`、`403 圣光净化`、`605 审判牵引` |
| `COMBO` | 装配 `ComboFeature`：在 `comboWindowMs`（如 `1200ms`）内连按依次触发 `comboStepEffects`（1→2→3段），超时自动重置第 1 段 | `101 狂怒三连击`、`301 影刃三连刺` |
| `PROJECTILE` | 前摇结束后按 `projectileCount` 与 `spreadAngle` 扇形发射 `ProjectileConfig[projectileId]` 载具，命中时投递弹头 | `201 烈焰火球`、`202 奥术飞弹(3发追踪)`、`302 淬毒飞镖(穿透)`、`504 弹射箭(链式)` |
| `TOGGLE` | 装配 `ToggleFeature`：首次按键开启并挂上 `toggleStatusIds`（前端切换 `activeIcon` 高亮），再次按键关闭并移除状态 | `104 铁壁护盾(减伤40%)`、`604 奉献光环(团队攻防)` |
| `SACRIFICE` | 装配 `ToggleFeature + PeriodicCostFeature`：开启后按 `periodMs` 周期扣血/扣蓝并持续对周围执行 `targetEffectIds` | `105 烈焰献祭` |
| `PASSIVE` | 装配 `PassiveStatusFeature`：学习技能时立即永久挂上 `passiveStatusIds`（不可主动按，自动通过属性修饰或 `EventBus` 生效） | `106 不屈战魂`、`306 致命剧毒`、`406 神圣恩典`、`606 不屈圣契` |

> **充能技能（Charge）**：任意 `ACTIVE` 技能只要把 `maxCharges > 1` 且配置 `chargeRecoverMs`（如游侠 `505 疾风步`：`maxCharges=2, chargeRecoverMs=5500`），即自动装配多充能回复 Feature！

### 2. `EffectConfig.xlsx` 参数格式速查（`params` 列，竖线 `|` 分隔）
| `effectType` | `params` 格式说明 | 例子 |
| --- | --- | --- |
| `DAMAGE` | `伤害类型(PHYS/MAGIC/TRUE)\|攻击倍率千分比\|固定值\|无视护甲千分比\|额外暴击千分比\|吸血千分比` | `PHYS\|1300\|30\|350\|0\|0`（130%物攻+30，无视35%护甲） |
| `HEAL` | `智力倍率千分比\|固定值\|最大生命千分比` | `1100\|40\|150`（110%法强+40+15%最大血量） |
| `APPLY_STATUS` | `statusId\|叠加层数` | `201\|1`（施加 1 层灼烧） |
| `REMOVE_STATUS_BY_TAG` | `tagId\|最多驱散数(0不限)` | `status.debuff\|0`（按标签继承树一键驱散全部负面状态） |
| `STATUS_TRANSFORM` | `源statusId\|目标statusId\|每层真伤倍率千分比` | `301\|201\|550`（暗影毒刃：将全部剧毒转化为灼烧并按层数爆真伤） |
| `STAT_MOD` | `attrId\|操作(ADD/MUL_PCT/OVERRIDE)\|数值` | `phy_attack\|MUL_PCT\|250`（物攻 +25%） |
| `ADD_SHIELD` | `固定盾值\|最大血量千分比\|攻击千分比` | `80\|350\|0`（80 + 35% 最大生命护盾） |
| `DASH` | `位移距离px\|是否瞬移(1/0)` | `280\|1`（奥术闪现瞬移 280px，内置防穿墙射线检测） |
| `KNOCKBACK` | `击退距离px\|撞墙眩晕statusId` | `160\|101`（游侠震退射击：击退 160px，撞墙附加 101 眩晕） |
| `PULL` | `牵引强度(0~1)` | `0.85`（圣骑士审判牵引：将敌人拉向法阵中心） |
| `TAUNT` | `嘲讽时长ms` | `4000`（强制锁定施法者 4 秒） |
| `SPAWN_FIELD` | `magicFieldId` | `202`（火球爆裂天赋在落点生成火焰魔法场） |
| `AURA_PULSE` | `半径px\|阵营(ALLY/ENEMY)\|statusId` | `300\|ALLY\|605`（奉献光环周期赋予 300px 友军攻防增益） |
| `DAMAGE_REDUCE` | `减伤千分比` | `400`（铁壁护盾监听 `damage_incoming` 减伤 40%） |
| `REFLECT_DAMAGE` | `反伤千分比` | `350`（荆棘圣盾监听 `damage_incoming` 反弹 35% 伤害，含递归深度上限防死循环） |
| `RESTORE_MANA` | `回蓝值` | `10`（暗影毒刃监听 `crit_hit` 暴击回蓝 10） |

> **Tag 条件连携与免疫**：任意 `EffectConfig` 均可填 `targetRequiredTags`（例如冰霜新星碎冰子效果要求目标已有 `status.freeze`，满足才触发双倍暴伤并飘字 `碎冰连携!`）与 `targetBlockedTags`（例如 `state.invulnerable` 免疫一切伤害与负面效果，`state.super_armor` 免疫控制）。

---

## 三、全部 6 大英雄 × 6 技能（36 英雄技能 + 1 进化技能）完整配置清单

### 1. 狂战士（`HeroId=1` · `barbarian` · 力量 24 / 耐力 22）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联（Effect / Status） | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `101` | 1 | 狂怒三连击 | `COMBO` | `SECTOR` | 0.7s / 0蓝 | `comboStepEffects=[1001,1002,1003]`（1.2s窗口） | 3段连击 ComboFeature + 末段击退 |
| `102` | 2 | 野蛮跳斩 | `ACTIVE` | `CIRCLE` | 5.0s / 18蓝 | `self=[1005 DASH]` + `target=[1006 伤害→sub 1007 眩晕101]` | 突进位移 + 子效果链 + 控制 Tag |
| `103` | 3 | 战争怒吼 | `ACTIVE` | `SELF` | 8.0s / 15蓝 | `self=[1008 → Status 102(isSave=true)]` → `1009物攻+25%/1010移速+20%` | Modifier 属性叠加 + 跨图/跨服持久化 Buff |
| `104` | 4 | 铁壁护盾 | `TOGGLE` | `SELF` | 2.0s / 10蓝 | `toggleStatusIds=[103]`（监听 `damage_incoming` → `1011 减伤40%`） | Toggle 开关技能 + 图标切换 + EventBus 改伤 |
| `105` | 5 | 烈焰献祭 | `SACRIFICE` | `SELF` | 2.0s / 8蓝+6血/0.6s | `toggleStatusIds=[104]` + `periodMs=600` + `target=[1012 灼烧伤害]` | 持续开关耗血光环 |
| `106` | 6 | 不屈战魂 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[105]`（耐力+12 + `damage_incoming_low_hp` 减伤20%） | 常驻被动 + 残血条件事件监听 |
| `199` | 1 | **狂斧裂地斩** | `ACTIVE` | `SECTOR` | 0.9s / 0蓝 | 天赋 `1003` 将 `101` 替换为 `199`（`target=[1016 大扇形高伤+击退]`） | `REPLACE_ABILITY` 技能进化替换 |

### 2. 元素法师（`HeroId=2` · `elementalist` · 智力 28）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联（Projectile / MagicField / Effect） | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `201` | 1 | 烈焰火球 | `PROJECTILE` | `LINE` | 1.2s / 12蓝 | `Projectile 201(LINEAR)` → 弹头 `2001伤害+2002灼烧(Status 201)` | 载体-弹头分离 + `REFRESH_AND_STACK` 3层灼烧 |
| `202` | 2 | 奥术飞弹 | `PROJECTILE` | `SECTOR` | 2.6s / 20蓝 | `Projectile 202(HOMING)` × 3发，30°散射 | 扇形多发 + 自动追踪转向弹道 |
| `203` | 3 | 烈焰风暴 | `ACTIVE` | `CIRCLE` | 6.0s / 28蓝 | `MagicField 201(PERIODIC 5s, 每0.5s)` → 伤害+叠灼烧 | 周期型区域魔法场载具 |
| `204` | 4 | 冰霜新星 | `ACTIVE` | `SELF` | 4.5s / 22蓝 | `2006 伤害` → `sub=[2008 碎冰(需status.freeze), 2007 冰冻(Status 202)]` | `targetRequiredTags` 碎冰元素连携 |
| `205` | 5 | 奥术闪现 | `ACTIVE` | `LINE` | 5.5s / 15蓝 | `self=[2009 瞬移280px + 解除state.rooted]` | 防穿墙瞬移 + 精准解定身 |
| `206` | 6 | 元素共鸣 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[203]`（智力+15% + 冷却缩减+10%） | 被动百分比属性与 CDR 联动 |

### 3. 暗影毒刃（`HeroId=3` · `assassin` · 敏捷 28 / 移速 285）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联 | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `301` | 1 | 影刃三连刺 | `COMBO` | `SECTOR` | 0.55s / 0蓝 | `comboStepEffects=[3001,3002,3003]`（每段叠 `Status 301 剧毒`） | 高速连击 + `INTENSITY` 强度叠加（5层毒） |
| `302` | 2 | 淬毒飞镖 | `PROJECTILE` | `LINE` | 2.4s / 14蓝 | `Projectile 301(piercing=true, maxPierce=4)` → 叠2层毒 | 直线穿透投射物（同一目标防重复命中） |
| `303` | 3 | 剧毒引燃 | `ACTIVE` | `CIRCLE` | 5.0s / 24蓝 | `target=[3008 STATUS_TRANSFORM: 301剧毒→201灼烧+每层真伤]` | **状态转化**（移除毒并按层数转燃引爆） |
| `304` | 4 | 暗影烟雾阵 | `ACTIVE` | `CIRCLE` | 7.0s / 20蓝 | `MagicField 301(ENTER_EXIT 4.5s)` → `Status 302 致盲减速40%` | 进出型光环魔法场（进圈挂、出圈自动删） |
| `305` | 5 | 暗影瞬步 | `ACTIVE` | `CURSOR` | 6.5s / 18蓝 | `self=[3011 瞬移 + Status 303(1.2s state.invulnerable)]` | 瞬移 + 短暂无敌互斥清控 |
| `306` | 6 | 致命剧毒 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[304]`（敏捷+15 + 监听 `crit_hit` 回蓝10） | 暴击事件监听 + 内置 CD 防刷屏 |

### 4. 圣光牧师（`HeroId=4` · `priest` · 智力 26 / 耐力 18）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联 | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `401` | 1 | 圣光弹 | `PROJECTILE` | `LINE` | 1.1s / 10蓝 | `Projectile 401(targetFaction=ALL)` → 弹头 `4001敌伤 + 4002友疗` | 单弹道按阵营自动分流敌伤/友疗 |
| `402` | 2 | 神圣庇护 | `ACTIVE` | `CIRCLE` | 3.5s / 22蓝 | `4003 → Status 401(ACCUMULATE_DURATION, isSave=true)`（回血+护盾） | **时长累加**叠加策略 + 护盾 + HOT |
| `403` | 3 | 圣光净化 | `ACTIVE` | `SELF` | 6.0s / 18蓝 | `allowInStun=true, allowInSilence=true` + `4006 REMOVE_STATUS_BY_TAG(status.debuff)` | **Tag 继承树批量驱散** + 被控可释放解控 |
| `404` | 4 | 惩戒法阵 | `ACTIVE` | `CIRCLE` | 6.5s / 26蓝 | `MagicField 401(NEAREST_N=2, 每0.8s)` → 伤害+定身 `402` | 魔法场目标数量筛选（最近 2 人） |
| `405` | 5 | 圣盾术 | `ACTIVE` | `SELF` | 12.0s / 30蓝 | `allowInStun=true` + `4009 → Status 403(3s state.invulnerable)` | **Tag 互斥表**触发自动清除所有负面状态 |
| `406` | 6 | 神圣恩典 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[404]`（监听 `damage_incoming_low_hp` 瞬回15%血，12s CD） | 危急被动急救 + 内置 CD |

### 5. 疾风游侠（`HeroId=5` · `ranger` · 敏捷 26 / 移速 280）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联 | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `501` | 1 | 穿云箭 | `PROJECTILE` | `LINE` | 1.0s / 8蓝 | `Projectile 501(piercing=true)` → `5001 物理穿透(无视35%护甲)` | 高速穿透 + 百分比破甲 |
| `502` | 2 | 震退射击 | `ACTIVE` | `SECTOR` | 4.5s / 16蓝 | `target=[5002 伤害 + sub 5003 KNOCKBACK(160px, 撞墙眩晕101)]` | 物理击退 + 障碍墙碰撞联动眩晕 |
| `503` | 3 | 冰霜陷阱 | `ACTIVE` | `CIRCLE` | 5.0s / 18蓝 | `MagicField 501(TRAP_ONCE, 预热600ms, 上限3个)` → 定身`501`+重伤`502` | 预热一次性陷阱 + 重伤减疗 50% |
| `504` | 4 | 弹射箭 | `PROJECTILE` | `LINE` | 4.0s / 20蓝 | `Projectile 502(impactStrategy=CHAIN, 4跳, 240px, 衰减85%)` | **链式弹射投射物** + Cue 闪电链渲染 |
| `505` | 5 | 疾风步 | `ACTIVE` | `LINE` | 0s / 2充能(5.5s) | `maxCharges=2` + `self=[5008 翻滚240px + Status 503 移速+35%(isSave)]` | **多充能 ChargeFeature** + 加速位移 |
| `506` | 6 | 鹰眼专注 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[504]`（暴击率 +15%） | 暴击属性被动加成 |

### 6. 圣骑士（`HeroId=6` · `paladin` · 耐力 26 / 力量 20）
| 技能ID | 槽位 | 名称 | 原型 | 预览 | 冷却/消耗 | 关键配置串联 | 演示的 GAS 核心机制 |
| :---: | :---: | --- | --- | --- | --- | --- | --- |
| `601` | 1 | 圣光重锤 | `ACTIVE` | `SECTOR` | 1.1s / 6蓝 | `6001伤害` → `sub=[6003 眩晕真伤(需state.stunned), 6002 短眩晕601]` | 眩晕 Tag 连携追加真实伤害 |
| `602` | 2 | 英勇嘲讽 | `ACTIVE` | `SELF` | 6.0s / 16蓝 | `self=[6005 霸体602(state.super_armor)]` + `target=[6004 TAUNT 4s]` | 强制嘲讽 + 霸体免控互斥 |
| `603` | 3 | 荆棘圣盾 | `ACTIVE` | `SELF` | 7.5s / 22蓝 | `Status 603`：`apply=6007护盾`、`event=6008反伤35%`、`remove=6009破盾震爆` | 护盾优先吸收 + 反伤防死循环 + 破盾触发 `RemoveEffects` |
| `604` | 4 | 奉献光环 | `TOGGLE` | `SELF` | 2.0s / 10蓝 | `toggleStatusIds=[604]`（每1s `AURA_PULSE` 赋予300px友军 `Status 605` 攻防增益） | 团队周期光环 Toggle |
| `605` | 5 | 审判牵引 | `ACTIVE` | `CIRCLE` | 6.5s / 24蓝 | `target=[6013 伤害 + sub 6014 PULL牵引 + 6015 沉默606]` | 聚怪牵引 + 沉默控制 |
| `606` | 6 | 不屈圣契 | `PASSIVE` | `NONE` | 被动 | `passiveStatusIds=[608]`（监听 `before_fatal` 保留1血 + `Status 607` 2s无敌+35%护盾，30s CD） | **致命伤拦截免死** + 护盾无敌联动 |

### 7. 野外怪物与精英首领技能（`HeroId=0` · 共 5 个技能）
- `901 骷髅挥砍`（近战扇形普攻）、`902 骷髅重击`（蓄力重击+眩晕）、`903 骷髅火球`（直线火球弹道）、`904 毒蛛喷毒`（召唤持续毒液魔法场 `MagicField 901`）、`905 炎魔烈焰新星`（Boss 大范围火焰爆发+灼烧）。

---

## 四、18 个英雄天赋修饰器配置清单（`TalentConfig.xlsx`）

| 英雄 | 天赋ID | 名称 | 修饰器类型 (`modifierType`) | 目标技能 (`targetId`) | 修饰参数 (`params`) | 生效效果 |
| --- | :---: | --- | --- | :---: | --- | --- |
| 狂战士 | `1001` | 蛮力觉醒 | `ATTRIBUTE` | `0` | `strength\|ADD\|20` | 永久力量 +20 |
| 狂战士 | `1002` | 连击大师 | `EFFECT` | `101` | `DAMAGE_MULT\|350` | 狂怒三连击伤害 +35% |
| 狂战士 | `1003` | 狂斧进化 | `REPLACE_ABILITY` | `101` | `199` | 将 `101` 替换为进化技能 `199 狂斧裂地斩` |
| 元素法师 | `2001` | 爆裂火球 | `PROJECTILE_PAYLOAD` | `201` | `EFFECT\|2014` | 火球命中后动态在落点生成火焰魔法场 |
| 元素法师 | `2002` | 烈焰增幅 | `EFFECT` | `201` | `DAMAGE_MULT\|300` | 火球伤害倍率 +30% |
| 元素法师 | `2003` | 奥术学识 | `ATTRIBUTE` | `0` | `intelligence\|ADD\|22` | 永久智力 +22 |
| 暗影毒刃 | `3001` | 疾影身法 | `ATTRIBUTE` | `0` | `agility\|ADD\|22` | 永久敏捷 +22 |
| 暗影毒刃 | `3002` | 毒爆专家 | `EFFECT` | `303` | `DAMAGE_MULT\|350` | 剧毒引燃伤害倍率 +35% |
| 暗影毒刃 | `3003` | 剧毒淬炼 | `PROJECTILE_PAYLOAD` | `302` | `STATUS\|301\|1` | 淬毒飞镖额外追加 1 层剧毒弹头 |
| 圣光牧师 | `4001` | 圣洁光辉 | `EFFECT` | `403` | `CD_REDUCE_PCT\|250` | 圣光净化冷却缩减 25% |
| 圣光牧师 | `4002` | 神圣祷言 | `ATTRIBUTE` | `0` | `intelligence\|ADD\|20` | 永久智力 +20 |
| 圣光牧师 | `4003` | 圣光惩戒 | `EFFECT` | `404` | `DAMAGE_MULT\|350` | 惩戒法阵伤害倍率 +35% |
| 疾风游侠 | `5001` | 穿甲矢 | `EFFECT` | `501` | `DAMAGE_MULT\|300` | 穿云箭伤害倍率 +30% |
| 疾风游侠 | `5002` | 连环弹射 | `PROJECTILE_PAYLOAD` | `504` | `STATUS\|201\|1` | 弹射箭每跳额外附加灼烧弹头 |
| 疾风游侠 | `5003` | 猎手迅捷 | `ATTRIBUTE` | `0` | `agility\|ADD\|20` | 永久敏捷 +20 |
| 圣骑士 | `6001` | 钢铁圣躯 | `ATTRIBUTE` | `0` | `vitality\|ADD\|24` | 永久耐力 +24 |
| 圣骑士 | `6002` | 圣锤神威 | `EFFECT` | `601` | `DAMAGE_MULT\|350` | 圣光重锤伤害倍率 +35% |
| 圣骑士 | `6003` | 威严审判 | `EFFECT` | `605` | `CD_REDUCE_PCT\|250` | 审判牵引冷却缩减 25% |

---

## 五、纯 Excel 扩展新技能 / 新英雄操作步骤（零代码修改）

例如要给元素法师把技能改成「三连穿透冰锥，命中冰冻并生成寒冰法阵」或新增第 7 个英雄：

1. **编辑 Excel**：
   - 如需新状态，在 `excel/Excels/StatusConfig.xlsx` 新增一行（指定 `durationMs`、`stackingPolicy`、`tags`、`applyEffectIds` 等）。
   - 在 `excel/Excels/EffectConfig.xlsx` 组合原子效果（如 `DAMAGE` + `subEffectIds` 挂 `APPLY_STATUS` 或 `SPAWN_FIELD`）。
   - 若为弹道/法阵技能，在 `ProjectileConfig.xlsx` / `MagicFieldConfig.xlsx` 新增载体行并填入 `payloadEffectIds`。
   - 在 `AbilityConfig.xlsx` 新增技能行（填 `archetype`、冷却、耗蓝、预览类型及上面刚配的 ID）。
   - 在 `HeroConfig.xlsx` 将技能 ID 加入对应英雄的 `abilityIds`（或新增第 7 行英雄）。
2. **一键 Luban 导出**：
   - 双击或命令行运行 `excel\导出配置.bat`（自动同步更新 `server/common/xls/*.go`、`server/config/json/*.json`、`client/src/config/json/*.json`、`client/src/config/gen/schema.ts`）。
3. **启动自检校验**：
   - 服务端 `server/common/config/luban_config.go` 在启动时会自动执行全表外键交叉校验（检查每个 `Hero -> Ability -> Effect/Status/Projectile/MagicField/Tag`、每个 `Map -> Monster` 是否存在断链），有配错会立即报错定位，彻底避免线上空指针！
