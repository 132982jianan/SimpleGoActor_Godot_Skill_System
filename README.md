# SimpleGoActor MMO 多英雄 GAS 技能系统（分布式 Go Actor + Vue 3 Canvas）

基于 **Go 1.27.5 组合式无锁 Actor 框架** + **老李 GAS（Gameplay Ability System）技能引擎** + **同构本服/跨服无缝传送架构** + **Vue 3 Canvas 2D 实时动作客户端** 构建的全栈分布式 MMO 游戏项目。

---

## 核心特性

- **100% Excel 驱动的老李 GAS 技能引擎**（零硬编码 `switch(abilityId)`）：
  - **6 大英雄 × 6 技能 + 1 天赋进化技能 + 5 野怪技能 = 42 个配置化技能**，涵盖连击（Combo）、开关光环（Toggle/Sacrifice）、多充能（Charge）、追踪/穿透/链式弹射投射物、周期/进出/陷阱魔法场、Tag 继承驱散与互斥免疫、碎冰/眩晕连携、毒转燃状态转化、破盾震爆、荆棘反伤防死循环、不屈免死拦截。
  - **18 个英雄天赋修饰器**：属性增益、技能增伤/减 CD、动态追加投射物弹头（如爆裂火球落点生火海）、技能进化替换（狂怒三连击 → 狂斧裂地斩）。
  - **13 张 Luban 4.11.0 Excel 配置表**统一导出 Go 代码、服务端 JSON、前端 TypeScript 与客户端 JSON，详见 [Excel 配置表与 36 技能配置指南](newbiz/02_Excel配置表与36技能配置指南.md)。
- **同构 Game 节点与无缝本服/跨服地图传送**：
  - 摒弃独立 `room` 服，`MapActor` 直接内嵌在同构 `game` 节点中，按 `--server-mode=normal|cross` 分别承载本服地图与跨服地图：
    - **本服节点 `game1`（`normal`，WS `:30100`）**：`1001 圣光演武主城`（安全区）、`1003 暗影荒野地牢`（骷髅战士/火焰法师/毒液蜘蛛/炎魔领主 Boss + 自由 PVP）、`1004 私人演武试炼房`（6 位房号隔离 `MapActor`）。
    - **跨服节点 `cross1`（`cross`，WS `:30101`）**：`1002 荣耀英雄竞技场(跨服)`（跨服 PVP 切磋 + 一键召唤 6 职业 AI 陪练英雄）。
  - 玩家走向传送阵按 `E` 或打开世界地图（`M`）跨服传送时，自动持久化长效 Buff 并签发短期 `transferToken`，前端无感切换 WebSocket 直连跨服节点并无缝落地。
- **单 Goroutine 无锁 Actor 并发模型**：
  - 业务层零 `sync.Mutex`、零分布式锁、零 Redis；全部在线状态由 `SessionActor`、`AccountActor`、`PlayerActor`、`MapActor`（20Hz / 50ms 权威驱动）、`MapDirectoryActor`、`OnlineRouteActor` 串行消费无锁 MPSC 邮箱维护。
  - 严格单向 DAG 防死锁：`MapActor` 绝不同步反调 `PlayerActor`/`SessionActor`，所有牌桌/场景广播、伤害飘字、Cue 特效与退图同步均走非阻塞异步 `Post`。
- **Vue 3 Canvas 2D 客户端 + 实时 GAS 调试面板**：
  - 60fps 实体插值、障碍墙碰撞与传送阵交互、对标老李 GAS 的 `CIRCLE/SECTOR/LINE/CURSOR/SELF` 施法预览指示器与智能施法开关、6 槽位动态动作条（冷却/充能/连击/开关高亮）。
  - 内置可折叠 **GAS 实时调试抽屉（按 `G`）**：点击任意玩家/AI/野怪实时查看其 `AttributeSet + Modifiers`、`TagContainer（含引用计数与继承父链）`、`Status`、`BehaviorTree` 节点与 `EventBus` 日志。
- **Insight 运维管理后台**：
  - 全集群活跃 `MapActor` 与实体 GAS 快照监控（清空 AI / 重置野怪 / 强关私人房）、玩家成长与跨图传送 GM 调参、Nacos 风格配置中心（Etcd 热更新）、逻辑时钟控制、封禁白名单、公告广播与审计日志。

---

## 集群拓扑与端口规划（4 类节点 · 7 容器集群）

| 容器服务 | 启动参数 | 宿主机对外端口 | 宿主机 RPC 端口 | 职责与承载内容 |
| --- | --- | :---: | :---: | --- |
| `portal` | `--kind=portal --id=1` | HTTP `30000` | `31000` | `/health`、`POST /api/login`（签发 HMAC 票据并分配低负载 `normal` 游戏服）、`GET /api/bulletins` |
| `game1` | `--kind=game --id=1 --server-mode=normal` | WS `30100` | `31200` | 本服同构游戏节点：`SessionActor / AccountActor / PlayerActor` + 本服 `MapActor`（`1001/1003/1004`） |
| `cross1` | `--kind=game --id=2 --server-mode=cross` | WS `30101` | `31201` | 跨服同构游戏节点：跨服 `MapActor`（`1002 荣耀英雄竞技场(跨服)`），支持本服玩家无感切服直连 |
| `center` | `--kind=center --id=1` | — | `31300` | `MapDirectoryActor`（6 位私人房号分配与路由）、`OnlineRouteActor`（全局在线与跨服顶号仲裁）、逻辑时钟 |
| `insight` | `--kind=insight --id=1` | HTTP `30500` | `31500` | Insight 运维 API + 托管 `insight_admin` SPA（默认超管 `admin` / `Admin@123456`） |
| `etcd` | v3.5.17 | `42379` | — | 服务注册发现、租约保活与 Nacos 风格配置中心 |
| `mongodb` | 5.0.14 | `47017` | — | 二层逻辑分库：`simplegoactor_mmo`（业务库）+ `simplegoactor_insight`（运维库） |

---

## 快速启动（纯 Docker 编译运行，宿主机无需安装 Go）

### 1. 启动 7 容器后端集群
确保 Docker Desktop 已运行，在仓库根目录或 `deploy/` 目录执行：
```bat
deploy\start.bat
```
> 脚本将自动在 Docker Go 1.27.5 容器内执行 `go vet`、全量单元测试（含 GAS 引擎单测、Luban 13 表校验与 4 类节点 DI 装配测试）、静态交叉编译 `gameserver`，并拉起全部 7 个容器。

停止集群：
```bat
deploy\stop.bat
```

### 2. 启动 Vue 3 MMO 客户端
```bash
cd client
npm install
npm run dev
```
浏览器打开 **http://127.0.0.1:5190**：
1. 输入任意账号登录 → 选择 6 大英雄之一创建角色 → 自动进入 **1001 圣光演武主城（本服 `game1`）**。
2. `WASD` 移动，鼠标瞄准，`1~6`（或 `Q/R/F/C/V/X`）施放技能，右键取消预览。
3. 走到右侧金色传送阵按 `E`（或按 `M` 打开世界地图）即可**无缝跨服传送至 `cross1` 承载的 `1002 荣耀英雄竞技场(跨服)`**，点击顶部「召唤 AI / 野怪 / 阵营」实战演练 6 英雄 36 技能；按 `K` 随时切换英雄、分配属性点与解锁 18 个天赋；按 `G` 打开 **GAS 实时调试面板**！

### 3. 访问 Insight 运维管理后台
浏览器打开 **http://127.0.0.1:30500**（默认账号 `admin` / 密码 `Admin@123456`）。

---

## 常用研发脚本

| 脚本 | 说明 |
| --- | --- |
| `excel\导出配置.bat` | 运行 Luban 4.11.0 导出全部 13 张 Excel 表至 Go / Server JSON / Client JSON / Client TS |
| `protobuf\导出协议.bat` | Docker 内生成 Go Protobuf/gRPC + 前端静态 `clientProto.js/.d.ts` |
| `server\insight_admin\build.bat` | 编译 Insight 运维后台前端并同步至 `deploy\data\insight\admin_dist` |
| `deploy\start.bat --no-pause --rebuild-admin` | 一键单测 + 静态编译 + 重建运维前端 + 启动 7 容器集群 |

---

## 目录结构

```text
├── excel/                  # Luban 4.11.0 工具链与 13 张 MMO GAS Excel 策划表
├── protobuf/               # client/ 与 rpc/ Protobuf 协议定义与导出脚本
├── server/                 # Go 1.27.5 分布式服务端单模块多包
│   ├── common/             # Actor 框架、DI、gRPC、MongoDB、Etcd、Luban xls、Proto
│   ├── portal/             # 入口登录服（/health, /api/login, /api/bulletins）
│   ├── center/             # 中心路由服（MapDirectoryActor, OnlineRouteActor, Clock）
│   ├── game/               # 同构游戏服（normal/cross）
│   │   └── modules/
│   │       ├── gas/        # 老李 GAS 技能引擎（tag/attribute/bt/eventbus/engine）
│   │       ├── mapscene/   # MapActor（20Hz 权威场景、AI、野怪、传送阵、碰撞）
│   │       ├── player/     # PlayerActor（成长、换英雄、天赋、本服↔跨服切服状态机）
│   │       ├── account/    # AccountActor（登录鉴权、创角）
│   │       └── session/    # SessionActor（WebSocket RSA+AES 长连接与心跳）
│   ├── insight/            # Insight 运维后端（地图监控、玩家调参、配置中心、审计）
│   ├── insight_admin/      # Insight 运维前端 SPA（Vue 3 + Element Plus）
│   └── config/             # 本地 bootstrap/net/deploy/mongo/log 配置与 Luban JSON
├── client/                 # Vue 3 + Vite + TS + Canvas 2D MMO 动作客户端
├── deploy/                 # docker-compose.yml（7 容器）与 start.bat / stop.bat
└── newbiz/                 # 架构改造计划与 36 技能 Excel 配置实战指南
```
