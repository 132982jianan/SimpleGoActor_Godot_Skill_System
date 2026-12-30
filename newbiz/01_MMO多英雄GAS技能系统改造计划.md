# SimpleGoActor MMO 多英雄 GAS 技能系统架构与实施计划

> **文档路径**：`newbiz/01_MMO多英雄GAS技能系统改造计划.md`  
> **参考蓝本**：  
> - **GAS 技能系统核心**：`E:\03_github_other\老李技能系统`（Godot 4.5 完整 Gameplay Ability System 插件）  
> - **MMO 地图与同步架构**：`E:\03_github\SimpleJavaActor`（同构 Game + `MapActor` 20Hz 状态同步、AOI、传送阵与 Canvas 2D 渲染）  
> - **Go 服务端底座规范**：本仓库 `AGENTS.md`（Go 1.27.5 无锁 MPSC Actor、DI 零 `init()`、gRPC+Protobuf、RSA+AES WS、etcd、MongoDB 零 Redis、Luban 4.11、纯 Docker 编译部署）  
> **状态**：待审核（审核通过后按第 11 章里程碑分阶段落地）

---

## 1. 项目定位、改造目标与核心共识

### 1.1 改造边界
彻底移除本仓库原有「幼麟四川麻将（`xzdd`/`xlch`）」业务与独立 `room` 微服务，完整复用现有 **SimpleGoActor 服务端工程底座** 与 **Vue 3 `client/` 通信底座**，将其重构为一个面向生产级工程实践的 **分布式实时 MMO 多英雄 GAS 技能战斗游戏**：

1. **标准 MMO 游戏全流程**：
   - 玩家在 Vue 客户端输入账号 `LoginName` -> 经 `portal` 登录鉴权获取短期 HMAC 票据与同构 `game` 节点 WS 地址；
   - 建立 RSA+AES 加密长连接 -> 首次登录选择初始英雄（6 选 1）与昵称创角 -> 自动进入 MMO 世界主城地图（`MapActor`）；
   - 玩家可在地图内自由移动、通过 **传送阵（Portal）** 或地图菜单在不同地图间无缝传送（主城演武场 / PVP 英雄竞技场 / 暗影荒野地牢 / 私人演武副本），支持多玩家同图实时联机、PVP 切磋、打野怪/精英首领以及召唤 AI 英雄陪练；
   - 局内支持实时切换 6 大英雄、分配属性点、点亮天赋修饰器（动态改属性/增伤/给弹道追加弹头/替换技能），角色档案与长效 Buff 持久化至 MongoDB（零 Redis）。
2. **老李 GAS 技能系统完整工程化落地到 Go 服务端**：
   - 服务端权威运行全部 GAS 核心模块于 `MapActor` 单 goroutine 无锁邮箱内（20Hz / 50ms 固定步长 Tick），杜绝外挂并严守零 `sync.Mutex` / 零分布式锁红线；
   - 客户端（Vue 3 + TypeScript + Pinia + 原生 HTML5 Canvas 2D）负责 **施法瞄准预览（圆形/扇形/直线/光标 + 智能施法开关）**、平滑移动插值、**Cue 视觉表现渲染** 以及可折叠的 **GAS 实时调试面板**（属性/Modifier、Tag 引用计数与继承链、Status 叠层、行为树运行节点）。
3. **同构 4 类节点架构（移除独立 `room` 进程）**：
   - 参考 `SimpleJavaActor`，将 `MapActor` 直接承载在同构 `game` 节点中，取消独立 `room` 节点，大幅降低高频战斗与地图传送的跨进程 RTT 延迟，同时保留 `center` 全局在线路由、地图目录与跨服同构扩展能力。

---

## 2. 总体架构与同构 4 类节点拓扑

```mermaid
flowchart LR
    Client["Vue 3 + Canvas 2D MMO客户端 (:5190)"] -->|1. HTTP POST /api/login| Portal["portal (:30000)"]
    Client -->|2. RSA+AES 加密 WS| Game1["game1 同构游戏服 (:30100)<br/>Session / Account / Player / MapActor"]
    Client -.->|同构扩展/跨服预留| Game2["game2 同构游戏服 (:30101)"]

    Game1 -->|同步 gRPC 在线路由/顶号/地图目录| Center["center (:31300)<br/>OnlineRouteActor / MapDirectoryActor"]
    Game2 -.->|同步 gRPC| Center

    Admin["Insight 运维后台 (:30500)"] -->|JWT + gRPC 地图监控/玩家调级/热更| Center
    Admin -->|实时查看 MapActor / 推送状态| Game1

    Center --- DB[("MongoDB 5.0 二层分库<br/>simplegoactor_mmo<br/>simplegoactor_insight")]
    Game1 --- DB
    Admin --- Etcd[("etcd v3.5<br/>服务发现 & Nacos风格配置中心")]
```

### 2.1 容器集群与端口规划（7 容器默认集群，预留 `game2` 扩展）

沿用 `+10000` 宿主机端口偏移（`RPC_CONFIG_PORT_OFFSET=10000`），移除原 `room1`、`room2` 容器：

| 容器服务 | 启动参数 | 宿主机对外端口 | 宿主机 RPC 端口 | 授权 MongoDB 分库 | 核心职责与承载 Actor |
| --- | --- | :---: | :---: | --- | --- |
| `portal` | `--kind=portal --id=1` | HTTP `30000` | `31000` | `insight` | `/health`、`POST /api/login`（账号 `LoginName` 登录签发 HMAC 票据并分配同构 `game` WS 地址）、`GET /api/bulletins` |
| `game1` | `--kind=game --id=1` | WS `30100` | `31200` | `mmo` + `insight`（只读封禁） | 同构 MMO 核心服：`SessionActor`、`AccountActor`、`PlayerActor`、**`MapActor`**（20Hz 权威世界引擎 + 完整 GAS 技能引擎 + 野怪/AI 英雄状态机 + 传送阵切图） |
| `game2`（可选） | `--kind=game --id=2` | WS `30101` | `31201` | `mmo` + `insight` | 同构水平扩展节点（默认 `docker-compose` 可用 `--profile multi-game` 启用，单机双开默认直连 `game1` 同图联机） |
| `center` | `--kind=center --id=1` | — | `31300` | `mmo` | `OnlineRouteActor`（全局在线路由与跨 Game 顶号仲裁）、`MapDirectoryActor`（公共图分线与私人演武房 6 位房号目录）、分布式逻辑时钟 |
| `insight` | `--kind=insight --id=1` | HTTP `30500` | `31500` | `insight` + `mmo` | 运维后台 SPA：玩家档案/英雄/等级/天赋点调整、活跃 `MapActor` 与实体实时监控、公告/封禁/白名单、配置中心热更、etcd 浏览、时钟与 Actor 监控 |
| `etcd` | v3.5.17 | `42379` | — | — | 服务注册发现、租约保活与动态配置中心 |
| `mongodb` | 5.0.14 | `47017` | — | 二层分库 | `simplegoactor_mmo`（业务库）+ `simplegoactor_insight`（运维库），坚持**零 Redis** |

### 2.2 节点内无锁并发与单向 DAG 红线
1. **单向调用链严防死锁**：
   - `SessionActor -> AccountActor / PlayerActor`
   - `PlayerActor -> Center(OnlineRouteActor / MapDirectoryActor)`（同步 RPC）
   - `PlayerActor -> MapActor`（本进程 `ActorGroup.Call` 请求进图/离图/切图/施法/移动/换英雄/学天赋）
   - **`MapActor` 严禁同步反向 `Call` `PlayerActor` 或 `SessionActor`**：`MapActor` 下发实体快照、移动广播、施法/弹道/魔法场/Buff/Cue/血蓝同步一律通过 **非阻塞异步 `ActorGroup.Post`** 投递给 `SessionActor`（或通知 `PlayerActor` 异步更新持久化摘要），100% 杜绝环路死锁。
2. **业务层零 `sync.Mutex`**：`MapActor` 内部全部世界状态（网格碰撞、实体表、GAS 组件、行为树、投射物、魔法场、事件总线、定时器）由该 `MapActor` 的单一 MPSC 消费 goroutine 独占读写。

---

## 3. 老李技能系统（GAS）到 Go MMO 服务端核心架构映射

完整吸收 `E:\03_github_other\老李技能系统` 的 10 大 GAS 模块，并针对 Go 语言特性与 MMO 服务端权威架构进行工程化重构（独立归口至 `server/game/modules/gas/` 与 `server/common/config/gas`）：

| # | 老李技能系统（Godot GDScript） | Go 服务端 MMO 落地方案 | MMO 联机增强点 |
| --- | --- | --- | --- |
| 1 | `GameplayTagManager`（层级标签、继承、引用计数、互斥） | `gas/tag`：`TagRegistry`（启动期预构建继承链与互斥只读表）+ 每实体 `TagContainer`（`tag -> refCount` + 脏查询缓存） | 状态位/标签变化自动增量同步至客户端，供前端图标与调试面板展示 |
| 2 | `GameplayAttributeSet` + `GameplayVitalAttributeComponent` + `ScalableValue` | `gas/attribute`：`AttributeContainer`（一级属性 `strength/intelligence/agility/vitality` 自动联动二级属性 `phy_attack/magic_attack/defense/crit_rate/move_speed/max_health/max_mana/cdr` + 等级成长曲线 `ScalableValue` + `ADD/MUL/OVERRIDE` 按 `sourceId` 回滚）+ `VitalContainer`（`health/mana` 扣血/回复/自然回蓝） | 区分 `AOI_ALL`（血/蓝/护盾/移速）与 `SELF_ONLY`（完整面板与 Modifier 来源明细）分级同步 |
| 3 | `BTNode` / `BTInstance` / `BTBlackboard` + `AbilityNode*` | `gas/bt`：无锁轻量级 Go 行为树解释器（`Sequence / Selector / Switch / Wait / WaitSignal / RepeatPeriodic / Inverter / CheckVar` + `Blackboard`）+ 技能专用动作节点（`PlayAnim / CommitCooldown / CommitCost / FaceTarget / TargetSearch / ApplyEffect / ApplyStatus / RemoveStatus / SpawnProjectile / SpawnMagicField`） | 由 `MapActor` 50ms Tick 串行驱动 `btInstance.Tick(dt)`；支持眩晕/沉默/死亡安全打断并调用 `ResetTree()` |
| 4 | `GameplayAbilityDefinition` / `Instance` + `GameplayAbilityFeature` | `gas/ability`：`AbilityComponent` 管理角色已学技能、输入/槽位映射、当前施法与打断；内置 5 大原型构树工厂（`Active / Combo / Projectile / Toggle / Sacrifice`）及全套可组合 Feature（`Cooldown / Cost / Toggle / PassiveStatus / EffectModifier / ProjectilePayloadModifier / DynamicIcon`） | 支持连击窗口（`BTWaitSignal` 接收客户端二次按键推进连击段数）与开关技动态图标同步 |
| 5 | `GameplayStatusData` / `Instance`（Duration / Stacking / Priority / Periodic / EventListener） | `gas/status`：`StatusComponent` 支持 4 种叠加策略（`RefreshDuration`、`Intensity`、`AccumulateDuration`、`RefreshAndStack`）、Priority 优先级顶替、周期跳伤/回血、事件监听（如受击减伤护盾/反伤/暴击回血）、Apply/Remove 效果 | 支持 `isSave` 长效状态导出为 `SavedStatus` 写入 `DbPlayer`，切图与断线重连无缝保留 |
| 6 | `GameplayEffect` + `GameplayFilter` + `DamageCalculator` | `gas/effect`：`Effect` 支持 `Filters`、`targetRequiredTags`（连携触发如碎冰）、`targetBlockedTags`（免疫如 `state.invulnerable`）、`SubEffects` 递归执行；提供 11 类原子效果（含 `ApplyDamage`、`ApplyStatus`、`AttributeModifier`、`DispelStatus`、`ModifyIncomingDamage`、`ModifyVital`、`SingleFrameMotion`、`SpawnMagicField`、`StatusTransform(毒转燃)`、`Taunt`、`ReduceCooldown`） | `DamageCalculator` 统一走「免疫 -> 攻防穿透 -> 暴击 -> 事件改伤(减伤盾) -> 护盾吸收 -> 扣血 -> 吸血 -> 反伤(带 `chainDepth<=4` 防死循环) -> 死亡」管线 |
| 7 | `ProjectileBase` / `MagicFieldBase`（载具-弹头模式） | `gas/entity`：服务端 20Hz 物理模拟 `ProjectileEntity`（`Linear / Homing` 移动策略、`Piercing` 穿透、`ChainImpact` 链式弹射策略，携带 `payloadStatuses`）与 `MagicFieldEntity`（进出即时型 / 周期型 / 陷阱触发型，`ALL / RANDOM / NEAREST` 目标筛选） | 载具与地图网格碰撞（防穿墙）统一在 `MapActor` 结算，生成/更新/销毁以轻量化事件包同步客户端 |
| 8 | `TargetingStrategy` + `AbilityPreviewStrategy` | 客户端负责 `PreviewStrategy` 指示器（圆形/扇形/直线/地面/光标 + 智能施法开关）；服务端负责 `TargetingStrategy`（`Self / Ground / Directional / CircleArea / Sector / Line / Ring / MeleeBox`）权威选目标与距离/掩体校验 | 杜绝客户端改包超距或穿墙打人 |
| 9 | `GameplayCueManager` + `AbilityEventBus` | 服务端 `AbilityEventBus` 场景内同步派发（`ability_activated / damage_incoming / damage_dealt / crit_hit / status_applied / entity_killed / before_fatal`）；`CueEmitter` 将 `CueId + 位置/方向/目标/参数` 聚合打包为 `MapCuePush` 经 AOI 广播 | 彻底实现服务端逻辑与 Vue Canvas 2D 视觉表现解耦 |
| 10 | `TalentSystem`（属性/效果/弹头/替换技能修饰器） | `gas/talent`：`TalentComponent` 管理角色已解锁天赋，支持 4 类运行时修饰器：`AttributeModifier`、`EffectModifier`（增伤/减耗/减 CD）、`ProjectilePayloadModifier`（如火球命中追加火焰魔法场）、`ReplaceAbilityModifier`（技能进化替换） | 天赋列表持久化至 `DbPlayer`，局内随时可点亮/洗点实时生效 |

### 3.1 GAS 技能执行时序（客户端预览 -> 服务端行为树 -> Cue 表现）

```mermaid
sequenceDiagram
    participant C as Vue 3 客户端
    participant G as Game(PlayerActor)
    participant M as Game(MapActor / GAS引擎)
    participant O as 同图其他玩家(SessionActor)

    Note over C: 1. 按下技能键（非智能施法）-> 显示圆形/扇形/直线/光标预览
    C->>G: MapCastAbilityReq(abilityId, targetEntityId, aimX, aimY, dirX, dirY)
    G->>M: ActorCall MapCastAbilityAsk
    M->>M: 2. AbilityComponent.TryActivate()<br/>校验 Tag(未眩晕/沉默) + Cooldown + Cost + 射程
    alt 校验失败
        M-->>G: ErrorCode(冷却/蓝量/被控/超距)
        G-->>C: MapCastAbilityResp(code!=OK)
    else 校验通过：启动 BTInstance（行为树）
        M-->>G: MapCastAbilityResp(OK, cdEndMs, comboStage, toggleActive)
        G-->>C: MapCastAbilityResp(OK)
        loop MapActor 50ms Tick 驱动行为树与载具
            M->>M: BTSequence: PlayAnim -> Wait(前摇) -> CommitCD/Cost -> TargetSearch -> ApplyEffect/SpawnProjectile/SpawnMagicField -> Wait(后摇)
            M->>M: DamageCalculator + StatusComponent + TagManager + EventBus
            M-->>O: 异步 Post: MapCuePush / MapCombatHitPush / MapProjectilePush / MapFieldPush / MapStatusChangePush / MapEntityStatPush
            M-->>C: 异步 Post: 同上 + 自身完整属性/GAS调试快照
        end
    end
```

---

## 4. MMO 世界观、地图拓扑与完整游戏流程

### 4.1 玩家标准 MMO 体验闭环
1. **登录（`LoginView`）**：输入账号 `LoginName`（如 `hero01`）-> 请求 `portal` `POST /api/login` -> 自动连接 `game1` 加密 WebSocket。
2. **选英雄创角（`CreateRoleView`）**：首次登录输入昵称，从 6 大英雄中任选初始职业（展示英雄定位、一级属性雷达与 6 个技能预览），创建角色自动获赠初始等级 Lv.1、基础属性点与 3 点初始天赋点。
3. **无缝入图（`WorldView`）**：登录成功后直接进入玩家上次下线所在地图（新角色默认进入 `1001 圣光演武主城`），无须经过棋牌大厅；屏幕右上角提供「小地图 / 地图传送 / 私人演武房 / 切英雄 / 天赋树 / GAS 调试」功能栏。
4. **地图传送（`MapChangeMapReq`）**：
   - **场景传送阵**：操控英雄走到地图发光传送门区域按 `E` 或点击传送门图标，服务端校验后原子完成「旧 `MapActor` 离图 + 持久化长效 Status -> 目标 `MapActor` 进图 + 下发全量场景快照 `MapEnterResp`」；
   - **快捷传送 / 私人演武房**：也可点击右上角世界地图一键传送至公共地图，或创建/输入 6 位房号加入独立 `MapActor` 私人演武房（方便 1v1 切磋或单独测试技能）。

### 4.2 四张内置 MMO 地图模板规划

| 地图 ID | 地图名称 | 类型 | 尺寸（逻辑像素） | 战斗规则 | 场景内容与传送阵 |
| :---: | --- | --- | :---: | --- | --- |
| `1001` | **圣光主城广场** | 公共常驻图 | `1600 × 1200` | 安全区（禁 PK，允许对自身施放增益/开关/闪现测试） | 喷泉广场、英雄转职雕像（快捷切换 6 职业）、2 个发光传送阵（东门 -> `1002 英雄竞技场`，北门 -> `1003 暗影荒野地牢`） |
| `1002` | **荣耀英雄竞技场** | 公共常驻图（支持多线） | `1800 × 1200` | **纯 PVP 自由切磋**（玩家间可自由交战，支持一键切换阵营红/蓝队） | 罗马柱/石墙掩体（用于验证射线防穿墙与游侠撞墙眩晕）、**可一键召唤/清除 6 职业 AI 英雄陪练**（AI 同样挂载完整 GAS 与 6 技能！）、传送门回 `1001` |
| `1003` | **暗影荒野地牢** | 公共常驻图 | `2400 × 1600` | **野外 PVE + 自由 PVP** | 刷新巡逻/反击野怪群（**骷髅战士、火焰骷髅法师、毒液蜘蛛、精英首领·炎魔领主**，全部挂载 GAS 组件并会释放真实技能与 Buff），击杀野怪获取经验升级与天赋点；传送门回 `1001` 与 `1002` |
| `1004` | **私人演武试炼房** | 按需动态创建（6 位房号） | `1600 × 1200` | 房主可随时切换 PVP/PVE，房内自由召唤指定职业 AI 英雄或指定野怪 | 独立隔离 `MapActor`，无外人打扰，适合两人约定房号切磋或针对性测试某套 GAS 技能连携 |

---

## 5. 六大英雄 × 6 技能（36 技能）与 18 天赋完整设计矩阵

所有 6 名英雄均支持在安全区或通过「英雄切换面板」一键切换（保留等级与进度），每名英雄拥有 **6 个技能（普攻/连招 + 4 个核心技能 + 1 个被动）** 和 **3 个局内可选天赋（总计 36 技能 + 18 天赋）**，100% 覆盖老李技能系统的全部原型与特性：

### 5.1 狂战士（`heroId = 1`，Barbarian — 致敬老李原版主角）
> 主属性：力量（Strength）+ 耐力（Vitality）｜核心验证：`ComboAbility` 连击窗口、`ToggleAbility` 动态图标、`SacrificeAbility` 献祭光环、`PassiveStatusFeature` 减伤事件监听

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `101` | **狂怒三连击** | `ComboAbility` | 3 段连招（`BTWaitSignal` 1.2s 连击窗口）：①横斩 -> ②重劈 -> ③裂地重击（扇形击退+高倍率伤害） |
| `2` | `102` | **野蛮跳斩** | `ActiveAbility` | 地面圆形预览 -> `SingleFrameMotion` 突进落地 + 圆形 AOE 伤害 + 附加 `state.stunned`（1.5s 眩晕） |
| `3` | `103` | **战争怒吼** | `ActiveAbility` | 自身瞬发 -> 施加 6s `buff_battle_cry`（`AttributeModifier` 物攻 +25%、移速 +20%，到期自动按 `sourceId` 回滚） |
| `4` | `104` | **铁壁护盾** | `ToggleAbility` | 开关技（`ToggleFeature` + `DynamicIconFeature` 激活切换图标）：持续扣蓝并挂载减伤护盾 Status（`FeatureEventListener` 监听 `damage_incoming` 触发 `ge_modify_incoming_damage` 减伤 40%） |
| `5` | `105` | **烈焰献祭** | `SacrificeAbility` | 开关光环（`ToggleFeature` + `BTRepeatPeriodic`）：持续消耗生命/法力，每 0.6s 对周围 180px 敌人造成灼烧伤害并附加 `status.burn` |
| 被动 | `106` | **不屈战魂** | `PassiveAbility` | `PassiveStatusFeature`：永久提升耐力/护甲，生命低于 30% 时触发受击事件额外减伤 20% |

- **配套天赋**：①「力量强化」（`TalentAttributeModifier` 力量 +20）②「连击大师」（`TalentEffectModifier` 三连击终结段伤害 +40%）③「狂斧进化」（`TalentReplaceAbilityModifier` 将普攻替换为强化重斧连斩，对标老李 `replace_sword_ability`）。

### 5.2 元素法师（`heroId = 2`，Elementalist）
> 主属性：智力（Intelligence）｜核心验证：`ProjectileAbility`（直线/扇形追踪）、`MagicField` 周期火海、Tag 继承与 `targetRequiredTags` 碎冰连携、`TalentProjectilePayloadModifier`

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `201` | **烈焰火球** | `ProjectileAbility` | 光标/方向预览 -> 发射直线火球载具（`LinearMovementStrategy`），命中传递伤害 + `status.burn`（3 层 `StackingRefreshAndStack` 周期灼烧） |
| `2` | `202` | **奥术飞弹** | `ProjectileAbility` | 30° 扇形齐射 **3 枚追踪弹道**（`HomingMovementStrategy` 自动锁定周边最近敌方单位），验证多投射物与追踪转向 |
| `3` | `203` | **烈焰风暴** | `ActiveAbility` + `MagicField` | 地面圆形预览 -> 生成持续 5s 的 `MagicFieldEntity` 火海，每 0.5s 周期对区域内 `ALL` 敌方施加伤害与灼烧 |
| `4` | `204` | **冰霜新星** | `ActiveAbility` | 自身 200px 圆形爆发 -> 施加 `status.freeze`（冰冻定身 `state.rooted` + 减速）；若目标已有 `status.freeze`，附加 SubEffect（`targetRequiredTags=["status.freeze"]`）触发 **1.8 倍碎冰连携暴伤** |
| `5` | `205` | **奥术闪现** | `ActiveAbility` | 方向瞬移 `SingleFrameMotion`（射线防穿墙，距离 280px），移除 `state.rooted` |
| 被动 | `206` | **元素共鸣** | `PassiveAbility` | `PassiveStatusFeature`：智力 +15%、回蓝速度 +40%、冷却缩减 +10% |

- **配套天赋**：①「爆裂火球」（`TalentProjectilePayloadModifier` 给火球弹头追加 `ge_spawn_magic_field`，命中时在落点额外生成爆炸火焰场，完美复刻老李 `fireball_explosion_modifier`！）②「烈焰增幅」（`TalentEffectModifier` 火球与烈焰风暴倍率 +30%）③「冰火交融」（火球命中 `status.freeze` 目标追加额外爆发）。

### 5.3 暗影毒刃（`heroId = 3`，Shadow Assassin）
> 主属性：敏捷（Agility）｜核心验证：`ge_status_transform`（毒转燃）、穿透弹道 `piercing`、进出型 `MagicField`、`state.invulnerable` 免疫

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `301` | **影刃三连刺** | `ComboAbility` | 极速 3 段近战连击，每段附加 1 层 `status.poison`（`StackingIntensity` 叠层剧毒，最高 5 层） |
| `2` | `302` | **淬毒飞镖** | `ProjectileAbility` | 直线**穿透投射物**（`piercing=true, maxPierceCount=4`），穿透沿途敌人均施加 2 层 `status.poison` |
| `3` | `303` | **剧毒引燃** | `ActiveAbility` | 区域检索敌人执行 `ge_status_transform`（复刻老李 `ge_poison_to_burn`）：将目标身上所有 `status.poison` 层数转化为高伤 `status.burn` 并按层数立即引爆真实伤害 |
| `4` | `304` | **暗影烟雾阵** | `ActiveAbility` + `MagicField` | 生成 4s 进出型 `MagicField`（`periodicTriggerInterval=0`）：敌人进入立即施加失明/减速 Status，离开自动移除 |
| `5` | `305` | **暗影瞬步** | `ActiveAbility` | 瞬移至目标身后 + 获得 1.2s `state.invulnerable`（短暂无敌，验证 `targetBlockedTags` 拦截伤害与控制） |
| 被动 | `306` | **致命剧毒** | `PassiveAbility` | `FeatureEventListener` 监听 `crit_hit`：暴击时额外附加 1 层中毒并回复 10 点法力 |

- **配套天赋**：①「剧毒蔓延」（淬毒飞镖穿透上限 +3 且伤害提升 25%）②「影步疾行」（暗影瞬步冷却 -30%）③「毒爆强化」（剧毒引燃每层引爆倍率 +35%）。

### 5.4 圣光牧师（`heroId = 4`，Holy Priest）
> 主属性：智力（Intelligence）｜核心验证：**标签继承驱散（`status.debuff` 批量清 `burn/poison/freeze`）**、`StackingAccumulateDuration`、`MagicField` `NEAREST/RANDOM` 选择模式、`state.invulnerable`

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `401` | **圣光弹** | `ProjectileAbility` | 直线弹道：命中敌方造成法术伤害，命中友方（含队友）触发 `ge_modify_vital` 治疗（验证 `FilterTargetByTags` / 阵营过滤器） |
| `2` | `402` | **神圣庇护** | `ActiveAbility` | 为自身或友军施加持续 HoT 状态（`StackingAccumulateDuration` 重复施放累加持续时间）并附加吸收护盾 |
| `3` | `403` | **圣光净化** | `ActiveAbility` | 允许被控时施放 -> 执行 `ge_dispel_status` 按父标签 **`status.debuff`** 驱散全部子标签（自动识别并清除 `status.burn`、`status.poison`、`status.freeze`、`state.stunned`、`state.rooted`，完整验证 Tag 继承树！） |
| `4` | `404` | **惩戒法阵** | `ActiveAbility` + `MagicField` | 地面圆形法阵（`targetSelectionMode = NEAREST`, `targetCount = 2`）：每 0.8s 劈落圣雷打击最近 2 名敌人并附加 1.2s `state.rooted`（定身） |
| `5` | `405` | **圣盾术** | `ActiveAbility` | 赋予自身 3s `state.invulnerable`（免疫一切伤害与负面 Tag，触发互斥标签自动清除已有眩晕/定身） |
| 被动 | `406` | **神圣恩典** | `PassiveAbility` | `FeatureEventListener` 监听 `damage_dealt`/`damage_incoming`：受击血量低于 50% 时触发瞬回 15% 生命（12s 内置 CD） |

- **配套天赋**：①「圣洁光辉」（圣光净化驱散后额外恢复 12% 生命）②「多重惩戒」（惩戒法阵同时打击目标数 `targetCount` 提升至 4）③「神圣祷言」（治疗加成 +25%）。

### 5.5 疾风游侠（`heroId = 5`，Ranger）
> 主属性：敏捷（Agility）｜核心验证：直线矩形穿甲、击退撞墙判定、陷阱触发型 `MagicField`、投射物链式撞击策略（`ChainImpactStrategy`）、多充能

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `501` | **穿云箭** | `ProjectileAbility` | 直线高速穿透箭（`piercing=true`），无视 35% 防御，附带方向预览指示线 |
| `2` | `502` | **震退射击** | `ActiveAbility` | 扇形射击 + `SingleFrameMotion` 击退 160px；若击退射线碰触地图障碍墙体，额外施加 1.5s `state.stunned` |
| `3` | `503` | **冰霜陷阱** | `ActiveAbility` + `MagicField` | 地面布置陷阱（预热 0.6s，持续 15s，最多 3 个）；敌人踩入立即引爆造成范围伤害 + 2s `state.rooted` + 重伤（受疗 -50%） |
| `4` | `504` | **弹射箭** | `ProjectileAbility` | 挂载 `ChainImpactStrategy`（撞击策略）：命中首目标后自动向 240px 内最近敌人连续弹射最多 4 次，每次衰减 12% |
| `5` | `505` | **疾风步** | `ActiveAbility` | 2 层充能冷却（`CooldownFeature` 充能模式），向后/指定方向翻滚位移 + 3s 移速 +35% |
| 被动 | `506` | **鹰眼专注** | `PassiveAbility` | 暴击率 +15%、投射物飞行速度 +20% |

- **配套天赋**：①「连环弹射」（弹射箭最大弹射次数 +2 且衰减减半）②「冰晶陷阱」（冰霜陷阱触发半径 +30% 且附加 2 层减速）③「穿甲矢」（穿云箭伤害 +25%）。

### 5.6 圣骑士（`heroId = 6`，Paladin）
> 主属性：力量（Strength）+ 耐力（Vitality）｜核心验证：嘲讽强控、反伤事件监听（防递归死循环）、友方团队光环、聚怪牵引、致死拦截被动

| 槽位 | 技能 ID | 技能名 | GAS 原型 | 核心机制与验证模块 |
| :---: | :---: | --- | --- | --- |
| `1` | `601` | **圣光重锤** | `ActiveAbility` | 近战挥锤 + 0.8s 眩晕（对处于眩晕目标额外造成 30% 真伤） |
| `2` | `602` | **英勇嘲讽** | `ActiveAbility` | 260px 范围内强制野怪与 AI 英雄锁定自己攻击 4s（`state.taunted`），同时自身获得 4s 霸体（`state.super_armor` 互斥眩晕/定身/击退） |
| `3` | `603` | **荆棘圣盾** | `ActiveAbility` | 获得高额吸收护盾 + 5s 反伤 Status（监听 `damage_incoming` 反弹 35% 伤害，`chainDepth` 限制彻底杜绝双圣骑士互弹死循环）；护盾破碎时触发 `removeEffects` 圣光震爆 |
| `4` | `604` | **奉献光环** | `ToggleAbility` | 开关团队光环：每 1s 为周围 300px 友方施加/刷新 `buff_devotion`（攻防 +15%，`StackingRefreshDuration`） |
| `5` | `605` | **审判牵引** | `ActiveAbility` | 地面圆形聚怪：将 240px 内敌人向圆心牵引（霸体免疫）+ 伤害 + 2s `state.silenced`（沉默禁施法） |
| 被动 | `606` | **不屈圣契** | `PassiveAbility` | `FeatureEventListener` 监听 `before_fatal`：受到致命伤害时拦截死亡保留 1 点生命，立刻获得 2s `state.invulnerable` 与 35% 护盾（30s 内置 CD） |

- **配套天赋**：①「圣盾碎裂」（荆棘圣盾吸收量 +30% 且碎裂爆炸范围 +40%）②「光辉奉献」（奉献光环附带每秒 2% 生命恢复）③「威严审判」（审判牵引冷却 -25%）。

### 5.7 野怪与 AI 英雄陪练（100% 复用 GAS 引擎）
- **AI 英雄陪练（`1002 竞技场` / `1004 私人房`）**：可指定任意职业 `heroId=1..6` 生成，挂载完全相同的 `AttributeComponent / VitalComponent / TagContainer / StatusComponent / AbilityComponent`，内置轻量行为状态机（追击/保持射程/走位/按 CD 施放该职业 6 技能），供单人玩家随时实战测试 PVP 连招与反制。
- **野怪与首领（`1003 暗影荒野地牢` / `1004 私人房`）**：
  - `骷髅战士`（近战普攻 + 重击眩晕）、`火焰骷髅法师`（发射直线火球 + 灼烧）、`剧毒蜘蛛`（喷吐毒液魔法场 + 叠层中毒）、`精英首领·炎魔领主`（高血量 + 周期烈焰风暴 + 扇形火球齐射 + 狂暴增益 Status，击杀奖励大量经验与天赋点）。

---

## 6. Luban 4.11 配置表、MongoDB 分库与 Protobuf 协议规划

### 6.1 Luban 4.11 策划配置表清单（`excel/Excels/`，前后端共用）

移除原麻将 5 张表，新建 11 张 MMO + GAS 强类型配置表，导出 Go（`server/common/xls`）、JSON 与前端 TS（`client/src/config/gen`），并支持 etcd/Insight 热重载与校验失败回滚：

| 配置表 | 核心职责 |
| --- | --- |
| `GlobalConfig.xlsx` | 出生地图/坐标、初始属性点/天赋点、基础移速、心跳/复活/脱战回血参数、暴击默认倍率 |
| `TagConfig.xlsx` | 全部层级 Tag 定义（`id`、`parentTagId`、`displayName`、`mutuallyExclusiveTags`、`color`） |
| `HeroConfig.xlsx` | 6 大英雄定义（基础一级属性、成长系数、6 个初始技能 ID、3 个天赋 ID、外观色标/模型标识） |
| `HeroLevelConfig.xlsx` | 1~30 级升级经验、属性点/天赋点奖励、等级成长倍率曲线（供 `ScalableValue` 使用） |
| `AbilityConfig.xlsx` | 36 技能 + 怪物技能配置（原型 `Active/Combo/Projectile/Toggle/Sacrifice/Passive`、前/后摇、冷却/充能、蓝耗、连招段与窗口、预览与选目标几何、挂接 Feature/Effect/Status/Projectile/MagicField、可选自定义 BT JSON） |
| `StatusConfig.xlsx` | 全部 Buff/Debuff 定义（Duration、4 种 Stacking 策略、MaxStacks、Priority、Tags、Apply/Remove/Periodic Effects、EventListener 规则、CueId、是否持久化 `isSave`） |
| `EffectConfig.xlsx` | 原子效果配置（`effectType`、过滤条件、`targetRequiredTags`、`targetBlockedTags`、`subEffectIds`、参数列表、`cueId`） |
| `ProjectileConfig.xlsx` | 投射物载具配置（速度、半径、生命周期、移动策略 `LINEAR/HOMING`、穿透次数、撞击策略 `DEFAULT/CHAIN`、携带 `payloadStatusIds`、CueId） |
| `MagicFieldConfig.xlsx` | 魔法场载具配置（半径、持续时间、触发模式 `ENTER_EXIT/PERIODIC/TRAP`、触发间隔、目标选择 `ALL/RANDOM/NEAREST`、最大目标数、`payloadStatusIds`、CueId） |
| `TalentConfig.xlsx` | 18 个英雄天赋配置（所属英雄、修饰器类型 `ATTRIBUTE/EFFECT/PROJECTILE_PAYLOAD/REPLACE_ABILITY`、目标 ID、参数） |
| `MapConfig.xlsx` + `MonsterConfig.xlsx` | 4 张地图尺寸、障碍墙体矩形、传送阵坐标与目标地图、野怪刷新点与野怪技能/属性配置 |

### 6.2 MongoDB 5.0 二层逻辑分库（坚持零 Redis）

将原 `simplegoactor_mj` 迁移为 **`simplegoactor_mmo`**（`simplegoactor_insight` 保持运维审计/封禁/公告/白名单不变）：

| 集合名 | 核心文档结构 |
| --- | --- |
| `db_account` | 账号主键（`loginType + loginName`）、绑定的 `playerId`、在线占位 `onlineGameNodeId` 与过期心跳时间戳（复用原跨 Game 顶号机制） |
| `db_player` | `playerId`、`nickname`、`heroId`（当前英雄 1..6）、`level`、`exp`、`freeAttrPoints`、`allocatedAttrs`（已分配力量/智力/敏捷/耐力）、`freeTalentPoints`、`unlockedTalents`（按英雄分组的已解锁天赋列表）、`mapId`、`posX/posY`、`savedStatuses`（持久化长效 Buff）、`pvpKills`、`pvpDeaths`、`monsterKills` |
| `db_id_seq` | 全局原子发号器（`player`、`private_map_code`） |
| `db_global_clock` | 分布式逻辑时钟偏移量持久化 |

### 6.3 Protobuf 协议规范（全 `camelCase`、Req 奇数 / Resp&Push 偶数）

清理 `mahjong.proto` / `room_chat.proto` / `room_rpc.proto`，重构为以下清晰协议文件：
- **客户端协议 `protobuf/client/`**：
  - `msgId.proto`：全量消息号枚举（101~149 登录心跳、201~299 角色/英雄切换/属性点/天赋、301~420 地图进入/传送/移动/施法/取消引导/切开关/连击/复活/私人演武房/召唤AI与野怪、451~490 地图聊天与 GAS 调试开关）
  - `login.proto` / `common.proto` / `error.proto`（复用 `ClientMsg` 帧封装与登录创角协议，创角增加 `heroId`）
  - `hero.proto`：角色详情、切换英雄（`SwitchHeroReq/Resp`）、属性加点（`AllocateAttrReq/Resp`）、学习/重置天赋（`LearnTalentReq/Resp`、`ResetTalentReq/Resp`）、玩家属性面板同步
  - `map.proto`：进图/离图/传送阵切图（`MapEnterReq`、`MapChangeMapReq`）、私人演武房创/进/列表（`CreatePrivateMapReq`、`JoinPrivateMapReq`、`ListMapsReq`）、移动同步（`MapMoveReq/Push`）、**GAS 施法（`MapCastAbilityReq/Resp`、`MapCancelAbilityReq/Resp`）**、实体增删快照（`MapEntityChangePush`）、**弹道与魔法场同步（`MapProjectilePush`、`MapFieldPush`）**、**战斗命中与 Cue 表现（`MapCombatHitPush`、`MapCuePush`）**、**Status 与 Tag 增量同步（`MapStatusChangePush`、`MapTagChangePush`）**、**血蓝护盾与属性同步（`MapEntityStatPush`）**、**GAS 调试实时帧（`MapGasDebugPush`）**、召唤/清理 AI 英雄或野怪（`MapSpawnUnitReq/Resp`）、复活（`MapRespawnReq/Resp`）
- **服务端内部 RPC `protobuf/rpc/`**：
  - `actor_internal.proto`：严格遵循每个操作独立一对 `<Action>Ask` / `<Action>Answer`（严禁 `OpType` 大 `switch`），新增 `MapActor` 全套内部消息（`MapPlayerEnterAsk/Answer`、`MapPlayerLeaveAsk/Answer`、`MapPlayerMoveAsk/Answer`、`MapCastAbilityAsk/Answer`、`MapTickAsk/Answer` 等）
  - `game_rpc.proto`、`center_rpc.proto`、`runtime_rpc.proto`（删除 `room_rpc.proto`）

---

## 7. 服务端 Go 代码目录重构规划（严格遵循 AGENTS.md 红线）

严守 `AGENTS.md` 规范：1 结构体 1 文件、`actor/` 仅 3 文件（`*_actor.go`、`*_actor_id.go`、`*_actor_state.go`）、每客户端协议独立 1 个 `msg_*_handler.go`、零 `init()` 注册、所有 DI 在 `*_start.go` 集中声明、三级块注释与步骤注释。

```text
server/
├── common/
│   ├── db/mmo/                     # 新增：DbPlayer / DbAccount / SavedStatus（替换 db/mahjong）
│   ├── xls/                        # Luban 4.11 导出的 11 张 MMO+GAS Go 表代码
│   └── config/gas/                 # GAS 配置编译与校验模块（Tag 树缓存、Ability 原型预检）
├── portal/                         # 复用极简登录与公告入口（基本不动，移除麻将文案）
├── center/
│   └── modules/
│       ├── onlineroute/            # 复用 OnlineRouteActor（跨 Game 顶号与在线路由）
│       └── mapdir/                 # 替换原 roomdir：MapDirectoryActor（公共地图分线 + 私人演武房 6 位房号目录）
├── game/
│   ├── game_start.go               # 集中 DI 注册 + 全量绑定所有奇数 MsgId（TestAllNodeKindsDIWiring 强制验收）
│   └── modules/
│       ├── network/                # 复用 RSA+AES WS 网关与分发器
│       ├── session/                # 复用 SessionActor（3 文件）
│       ├── account/                # 复用 AccountActor（3 文件，创角支持选初始英雄）
│       ├── player/                 # 升级 PlayerActor（3 文件：档案/英雄切换/加点/天赋/长效 Status 存盘与切图协调）
│       ├── gas/                    # 【核心新增】老李 GAS 引擎纯 Go 无锁实现（按子包高内聚拆分）
│       │   ├── tag/                # TagRegistry + TagContainer（继承、引用计数、互斥、查询缓存）
│       │   ├── attribute/          # AttributeSet + ScalableValue + Modifier + VitalContainer
│       │   ├── bt/                 # BTNode / BTInstance / BTBlackboard / 组合节点 / 装饰节点 / AbilityNodes
│       │   ├── ability/            # AbilityComponent / Definition / Instance / 5大原型构树工厂 / 7类 Feature
│       │   ├── status/             # StatusComponent / Instance / Duration策略 / 4种Stacking策略 / Periodic / EventListener
│       │   ├── effect/             # Effect接口 / Filter / 11类原子 Effect / DamageCalculator & Strategy
│       │   ├── carrier/            # ProjectileEntity（Linear/Homing/Piercing/ChainImpact）+ MagicFieldEntity
│       │   ├── targeting/          # TargetingStrategy（Self/Ground/Circle/Sector/Line/Ring/Nearest/Random）
│       │   ├── talent/             # TalentComponent + 4类 TalentModifier
│       │   └── eventbus/           # 场景内同步 AbilityEventBus + CueEmitter
│       ├── mapscene/               # 【核心新增】MMO 场景与 MapActor（参考 SimpleJavaActor）
│       │   ├── actor/              # map_actor.go / map_actor_id.go / map_actor_state.go（严格 3 文件）
│       │   ├── engine/             # MapWorldEngine(20Hz Tick)、MapGrid(碰撞与射线防穿墙)、AOI、AI英雄与野怪状态机
│       │   ├── handler/            # 每个客户端地图/战斗协议独立 1 个 msg_*_handler.go
│       │   ├── manager/            # MapManager（常驻图启动、私人房管理、传送阵原子切图）
│       │   └── model/              # CombatEntity、Portal、MapSnapshot 等数据模型
│       └── actorhandler/           # Session / Account / Player / Map 4 个 ActorHandler 注册器
└── insight/ & insight_admin/       # 改造为 MMO 活跃地图 MapActor 监控、实体检视、玩家调级/赋天赋点
```

---

## 8. Vue 3 客户端（基于现有 `client/`）改造方案

完全基于现有 `client/`（Vue 3 + Vite + TypeScript + Pinia + protobufjs + node-forge），完整保留 `src/net/portalApi.ts`、`src/net/cryptClientCodec.ts`、`src/net/gameSocket.ts` 与 `src/config/lubanLoader.ts`：

### 8.1 页面与 Store 重构
- **移除**：`LobbyView.vue`、`TableView.vue`、`roomStore.ts`、所有麻将牌桌组件与麻将牌面/语音资源。
- **保留并升级**：
  - `LoginView.vue`：极简暗黑奇幻 MMO 风格账号登录页（`LoginName` 登录 + 公告栏）。
  - `CreateRoleView.vue`：6 大英雄立绘卡片展示 + 技能预览 + 昵称创角页。
  - `WorldView.vue`（全新核心主视图，16:9 响应式全屏舞台）：
    - `MapCanvas.vue`：原生 HTML5 Canvas 2D 60fps 渲染引擎（参考 `SimpleJavaActor` 的 `MapCanvas`）：
      - 地形地砖、障碍石墙、发光传送阵（靠近提示按 `E` 传送）；
      - 玩家/AI 英雄/野怪/首领实体平滑插值移动、朝向指示、职业色环与武器标识；
      - 实体头顶：名字+职业/等级、血条 + **护盾叠加条** + 蓝条、**Status Buff/Debuff 图标+叠层数字+倒计时扇形**、控制状态头顶图标（眩晕/冰冻/定身/沉默/无敌金身/霸体金边）；
      - **施法预览指示器（复刻老李 `AbilityPreviewStrategy`）**：非智能施法下按下技能键绘制半透明圆形/扇形/直线/射程圈与自定义光标，左键确认施法、右键取消；
      - **Cue 战斗表现层**：直线/追踪/穿透/链式弹道与粒子拖尾、烈焰风暴/烟雾/惩戒/陷阱魔法场光圈与倒计时、开关献祭/奉献光环贴身特效、连击挥砍弧光、伤害/暴击/治疗/护盾吸收/免疫/毒转燃 彩色飘字。
    - `ActionBar.vue`：底部 6 技能快捷栏（`1~6` / `QWER` 键位提示）、冷却遮罩与倒计时、**连击窗口高亮与阶段显示**、**开关技能动态图标切换**、充能角标、智能施法（Smart Cast）一键开关。
    - `HeroTalentModal.vue`：一键切换 6 英雄、属性点分配（实时预览一级 -> 二级属性变化）、3 选 N 天赋树点亮与洗点。
    - `MapControlPanel.vue`：小地图、世界地图一键传送、私人演武房创建/房号加入、竞技场一键召唤/清空指定职业 AI 英雄或野怪。
    - `GasDebugDrawer.vue`（可折叠右侧 GAS 调试抽屉，致敬老李 Panku/Debug 工具）：点击任意实体（自己/敌方玩家/AI/野怪）即可实时检视其 **一级/二级属性与 Modifier 来源列表、活跃 Tags（含引用计数与父标签继承关系）、Status 实例详情与剩余时间、当前正在执行的 BehaviorTree 节点高亮**。

---

## 9. Insight 运维后台与 Docker 部署改造

1. **`insight` 后端与 `insight_admin` SPA 改造**：
   - 将原“活跃牌桌房间”页替换为 **“MMO 活跃地图（MapActor）监控”**：查看每张公共图与私人房的在线玩家数、AI 英雄数、野怪数、活跃投射物/魔法场数，支持查看图内实体列表与一键销毁私人房/重置地图野怪；
   - 将原“玩家充房卡/战绩”页替换为 **“MMO 玩家档案与 GM 调参”**：按昵称/ID 检索玩家，实时在线调整等级、发放属性点/天赋点、强制切换英雄或传送回主城（在线即时推送客户端）；
   - 完整保留 **Nacos 风格配置中心（含 `log/debug/deploy.yml` 秒级热更与 `slog.LevelVar`）、Etcd 浏览、分布式时钟、节点/Actor 监控、封禁/白名单/公告/审计日志**。
2. **Docker Compose 编排更新（`deploy/docker-compose.yml`）**：
   - 移除 `room1`、`room2` 服务，默认一键拉起 **7 容器集群**（`etcd`、`mongodb`、`center`、`game1`、`portal`、`insight`，`game2` 归入 `multi-game` profile 随时可扩展）；
   - 保持 **纯 Docker 编译与单测**（宿主机无需安装 Go），`deploy/start.bat` 与 `deploy/stop.bat` 同步适配。

---

## 10. 风险控制与关键工程细节

| 风险点 | 应对方案 |
| --- | --- |
| **行为树/状态事件递归死循环**（如双圣骑士荆棘反伤互弹、事件监听器无限触发） | `EffectContext` 内置 `chainDepth` 计数器（上限 `4`），且反伤伤害标记 `isReflect=true` 禁止再次触发反伤；所有事件被动支持 `internalCooldownMs` 内置冷却 |
| **高频 20Hz 同步导致带宽抖动** | 移动仅同步路径变更/速度变更 + 客户端平滑预测插值；血蓝护盾/Status/Tag 采用脏标记每帧合并批量下发；`MapGasDebugPush` 仅对主动打开调试抽屉的玩家定向推送 |
| **属性与标签残留泄漏**（Buff 异常移除、切英雄、死亡、切图） | 所有属性 Modifier 强绑定 `sourceId`，Status 移除/死亡/切英雄时统一 `RemoveModifiersBySource`；Tag 严格走引用计数，切英雄/离图时按需清理临时 Tag 与中断正在运行的行为树 |
| **配置错误导致线上崩溃** | Luban 热加载采用“临时对象全量编译 + 交叉引用校验（Tag 父子环检测、Effect/Status/Ability ID 存在性校验）-> 全部通过后原子指针替换”，校验失败自动回滚保留旧配置 |
| **AGENTS.md 架构守卫** | 保留并升级 `TestAllNodeKindsDIWiring`（4 类节点全量 DI 接线与奇数 `MsgId` 零遗漏校验），新增 GAS 全套单元测试与无锁并发压测 |

---

## 11. 分阶段实施路线图与验收标准

| 阶段 | 里程碑目标 | 核心交付物 | 验收标准 |
| :---: | --- | --- | --- |
| **Phase 1** | 基础设施瘦身、同构 4 节点重构与 Luban/Proto 管线就绪 | 移除 `server/room` 及麻将业务代码；升级 `excel/` 11 张 MMO+GAS 配置表并导出 Go/JSON/TS；编写 `protobuf/client/` & `rpc/` 新协议并导出；改造 `center/mapdir` 与 `db/mmo`；更新 `deploy/docker-compose.yml` 与 `AGENTS.md` | 纯 Docker 执行 `go vet` / `go test` 通过，`TestAllNodeKindsDIWiring`（4 类节点）全绿 |
| **Phase 2** | 老李 GAS 引擎纯 Go 完整实现（`server/game/modules/gas/`） | 完成 Tag、Attribute/Vital/ScalableValue、BT+Blackboard、Ability+5大原型+7类Feature、Status+4种Stacking+EventListener、Effect+DamageCalculator、Projectile/MagicField、Targeting、Talent、EventBus 全部模块 | 编写覆盖全部 10 大 GAS 模块的 Go 单元测试（含连击、开关、献祭、4 种叠加、Tag 继承驱散、毒转燃、反伤防死循环、天赋追加火球爆炸场），纯 Docker 测试 100% 通过 |
| **Phase 3** | `MapActor` 20Hz 权威场景引擎、4 张地图、野怪与 AI 英雄 | 实现 `mapscene/`（`MapActor` 3 文件、`MapWorldEngine`、网格碰撞与防穿墙、AOI、传送阵切图、私人演武房、6 职业 AI 英雄与 4 种野怪状态机），打通 `PlayerActor <-> MapActor` 无锁异步通信 | 服务端集成测试验证：登录创角 -> 进主城 -> 传送竞技场/荒野 -> 施法命中 -> 断线重连恢复与长效 Status 持久化 |
| **Phase 4** | Vue 3 + Canvas 2D 客户端全功能实现（`client/`） | 改造 `LoginView`、`CreateRoleView`，新建 `WorldView`、`MapCanvas`（60fps 渲染 + 施法预览指示器 + 智能施法 + Cue 特效/飘字/弹道/魔法场）、`ActionBar`、`HeroTalentModal`、`MapControlPanel`、`GasDebugDrawer` | `npm run build` 零 TS/Vite 报错；浏览器打开 `http://127.0.0.1:5190` 单人与双开联机流畅运行 |
| **Phase 5** | Insight 运维后台 MMO 改造 | 改造 `server/insight` API 与 `server/insight_admin` SPA（活跃 `MapActor` 监控、实体检视、玩家调级/发属性点与天赋点），清理原麻将后台页面 | 构建 `insight_admin` 并通过 `http://127.0.0.1:30500` 验证实时运维操作与客户端即时推送 |
| **Phase 6** | 9/7 容器集群全链路联调、6 英雄 36 技能逐项回归与文档收口 | 使用 `deploy\start.bat` 一键拉起全集群，双开浏览器实测 6 英雄 36 技能、18 天赋、地图传送、PVP 切磋、AI 陪练、荒野打怪与 GAS 调试面板；更新 `README.md` 与 `AGENTS.md` | 全集群零异常日志、全部单测与实机交互验证闭环通过 |

---

> **请审核本计划**：如对 **6 大英雄技能细节、地图规则、GAS 模块范围或分阶段节奏** 有任何调整意见，请直接指出；确认无误后我将按 Phase 1 ~ Phase 6 逐步落地实施。
