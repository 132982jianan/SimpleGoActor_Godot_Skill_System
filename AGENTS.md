# SimpleGoActor MMO 多英雄 GAS 技能系统架构与开发规范（AGENTS.md）

本文档记录 `SimpleGoActor_MMO_GAS`（分布式多英雄 GAS 技能系统 MMO 游戏）的完整架构规范、4 类同构微服务节点拓扑、组合式 Go Actor 并发模型、老李 GAS 数据驱动引擎、本服/跨服无缝切服、二层逻辑分库、通信协议、目录规范与纯 Docker 编译部署方案。**所有后续编码与迭代必须严格遵循本规范。**

---

## 1. 项目总览与技术选型

| 维度 | 选型与约定 |
| --- | --- |
| 服务端语言与运行时 | **Go 1.27.5**（静态编译 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`，内嵌 `_ "time/tzdata"`） |
| 服务端模块组织 | `server/go.mod` 单模块多包聚合，编译为单一可执行文件 `gameserver`，按 `--kind / --id / --server-mode` 启动 4 类节点（`portal / game(normal|cross) / center / insight`） |
| 并发与 Actor 模型 | **组合式 Go Actor 框架**：`Actor[ID, State]` + `ActorGroup` + `ActorManager`，单 goroutine 串行消费 **无锁 MPSC 无界队列 + 1 缓冲 `chan struct{}` 唤醒信号**，业务层**严禁使用分布式锁与 `sync.Mutex` 维护共享可变状态** |
| 技能引擎（GAS） | **100% Excel 驱动的老李 GAS 引擎**（`server/game/modules/gas/`）：`TagRegistry/TagContainer`（继承+引用计数+互斥）、`AttributeContainer`（一级/二级属性+`ScalableValue`+`Modifier`+`Vital` 生命/法力/护盾）、`BehaviorTree` 技能状态机、`StatusComponent`（4 叠加策略/周期/`EventBus`/持久化）、`EffectExecutor`（88 原子效果与递归子效果）、`CarrierManager`（投射物与魔法场载具）、`TalentComponent`（18 天赋修饰器）；严禁 `switch(abilityId)` 硬编码 |
| 依赖注入与生命周期 | 轻量级结构体字段自动注入容器 `common/di`（小写私有字段 `` `inject:""` `` + 接口自动匹配 + 零 `init()` 注册）+ 各子模块 `*_start.go` 集中注册 + `Lifecycle` 顺序启动/逆序优雅停服 |
| 跨进程通信 | 显式 Protobuf + gRPC（`google.golang.org/grpc` + `google.golang.org/protobuf`），经 `rpc` 门面提供同步 `CallGame / CallCenter` 与 64 分片保序异步 `PostGame / PostCenter`；`option go_package` 不带冗余 `;clientpb`/`;rpcpb` 后缀 |
| 客户端长连接网关 | `github.com/gorilla/websocket`（`/ws`），`varint32` 长度分帧 + 首帧 `RSA/ECB/PKCS1Padding` 密钥交换 + `AES-128/ECB/PKCS5Padding` 全帧加密 + `ClientMsg` Protobuf（全协议 `camelCase` 字段名，`MsgId` 按 100 号段 + `///////////////////////////模块///////////////////////////` 隔离，`ErrorCode` 无冗余 `ERROR_CODE_` 前缀） |
| 入口服 Portal | Go 标准库 `net/http`（极简设计：仅 `/health`、`POST /api/login`（账号输入登录 `LoginDebug` + 微信 OAuth `LoginWx`，优先分配 `normal` 节点）与 `GET /api/bulletins`） |
| 服务注册与发现 | **etcd v3.5.17** + `go.etcd.io/etcd/client/v3`（基于 Lease/KeepAlive 临时注册与 Prefix Watch 订阅） |
| 数据库（零 Redis） | **MongoDB 5.0.14** + `go.mongodb.org/mongo-driver/v2/mongo`，严格二层逻辑分库：`simplegoactor_mmo`（业务库：`db_account / db_player / db_id_seq / db_global_clock`）与 `simplegoactor_insight`（运维库） |
| 策划数值与配置中心 | 本地极简引导 `server/config/bootstrap.yaml` + 基于 etcd 的 Nacos 风格配置中心（独立 `mongo/net/insight/log/debug/deploy.yml`）；游戏内 **13 张 MMO GAS 策划表**由 **Luban 4.11.0** 统一导出 Go（`server/common/xls`）、Server/Client JSON 与前端 TS（`client/src/config/gen`） |
| 前端客户端 | **Vue 3 + Vite + TypeScript + Pinia + protobufjs + node-forge + Canvas 2D**，60fps 实时动作渲染、施法范围预览指示器、跨服无感切服直连与内置 GAS 实时调试抽屉，独立运行于 `http://127.0.0.1:5190` |
| 编译、测试与部署 | **纯 Docker 编译与运行**（宿主机无需安装 Go）：华为云 SWR 镜像 + `GOTOOLCHAIN=auto` 自动启用 **Go 1.27.5** 容器执行 `go vet` / `go test` / 交叉编译，产物挂载至 `alpine:3.20` 容器，`deploy/start.bat` / `stop.bat` 一键管理 **7 容器集群** |

---

## 2. 四类同构节点拓扑、7 容器端口规划与二层分库

默认宿主机端口采用 `+10000` 偏移（`RPC_CONFIG_PORT_OFFSET=10000`），容器名以 `simplegoactor-*` 命名：

| 容器服务 | 启动参数 | 宿主机对外端口 | 宿主机 RPC 端口 | 授权 MongoDB 分库 | 核心职责与承载 Actor |
| --- | --- | :---: | :---: | --- | --- |
| `portal` | `--kind=portal --id=1` | HTTP `30000` | `31000` | `insight`（公告/封禁/白名单） | `/health`、`POST /api/login`（签发短期 HMAC 票据并按负载返回 `normal` 游戏服 WS 地址）、`GET /api/bulletins` |
| `insight` | `--kind=insight --id=1` | HTTP `30500` | `31500` | `insight` + `mmo` | 运维后台 `/api/admin/*`（JWT+Session 双重鉴权与审计）、MMO 玩家成长/英雄/传送调参、全集群活跃 `MapActor` 与 GAS 实体监控、公告/封禁/白名单、Nacos 风格配置中心、Etcd 浏览、时钟与节点/Actor 监控，直挂 `insight_admin` SPA |
| `game1` | `--kind=game --id=1 --server-mode=normal` | WS `30100` | `31200` | `mmo` + `insight`（只读封禁） | 本服同构游戏节点：`SessionActor`、`AccountActor`、`PlayerActor` + 本服常驻与私人 `MapActor`（`1001 圣光主城`、`1003 暗影荒野地牢`、`1004 私人演武房`） |
| `cross1` | `--kind=game --id=2 --server-mode=cross` | WS `30101` | `31201` | `mmo` + `insight`（只读封禁） | 跨服同构游戏节点：`SessionActor`、`AccountActor`、`PlayerActor` + 跨服常驻 `MapActor`（`1002 荣耀英雄竞技场(跨服)`），承接本服玩家携 `transferToken` 无感切服直连 |
| `center` | `--kind=center --id=1` | — | `31300` | `mmo`（`db_global_clock`） | `MapDirectoryActor`（全局唯一 6 位私人演武房号分配与节点路由）、`OnlineRouteActor`（全局在线路由与跨 Game/Cross 顶号仲裁）、逻辑时钟广播 |
| `etcd` | v3.5.17 | `42379` | — | — | 服务发现、健康租约与配置中心 |
| `mongodb` | 5.0.14 | `47017` | — | 二层逻辑分库 | 持久化存储（零 Redis） |

---

## 3. Actor 并发模型与防死锁红线

1. **串行无锁保证**：每个 Actor 由单一 goroutine 串行消费无锁 MPSC 邮箱，状态独占、零互斥锁、零分布式锁。`MapActor` 内独占 1 个 `MapWorldEngine + GasEngine`，以 20Hz（50ms）串行驱动全部玩家、AI 英雄、野怪、技能行为树、投射物与魔法场。
2. **跨节点/跨 Actor 严格单向 DAG**：
   - 允许同步调用：`PlayerActor -> Center(MapDirectoryActor / OnlineRouteActor)`、`PlayerActor -> MapActor`（同节点直接 `CallProto`）。
   - **严禁 `MapActor` 同步反向调用 `PlayerActor` 或 `SessionActor`**：`MapActor` 向客户端广播场景帧、飘字、Cue、GAS 调试快照，以及向 `PlayerActor` 通知击杀经验奖励，必须统一走非阻塞异步 `Post`。
   - **本服 ↔ 跨服切服流程**：`PlayerManager.HandleMapChangeMap` 离开旧 `MapActor` 并导出 `SavedStatuses` → 强制落库 `DbPlayer` → 签发 60s `transferToken` → 返回 `MapChangeMapResp(needTransfer=true, targetWsUrl, transferToken)` → 前端静默切换 WebSocket 至目标节点重新认证并进入目标地图。
3. **编码、拆分、命名与注释规范**：
   - 源码、YAML、Markdown 使用 UTF-8（无 BOM）+ LF；Windows `.bat` 脚本使用 UTF-8（无 BOM）+ CRLF 且仅使用 `%~dp0` 相对路径。
   - 禁止在业务包中使用 `init()` 做隐式注册；所有 DI Bean 统一在 `*_start.go` 中显式注册，且所有奇数客户端请求 `MsgId` 必须在 `game_start.go` 的 `network.BindHandlers` 中全量绑定（由 `TestAllNodeKindsDIWiring` 强制验收）。
   - **包与职责拆分**：尽量 1 个 `type ... struct` 独立 1 个 `.go` 文件；每个业务模块的 `actor/` 目录严格仅保留 3 个核心文件（`*_actor.go`、`*_actor_id.go`、`*_actor_state.go`）；每个客户端协议 Handler 独立 1 个 `msg_*_handler.go` 文件。
   - **协议职责单一与 `camelCase` 规范**：所有 `.proto` 字段名统一小驼峰；`msgId.proto` 每个模块占 100 个号段并用 `///////////////////////////模块名///////////////////////////` 分隔；`error.proto` 基础错误码使用简洁无前缀名（`OK/UNKNOWN/INVALID_PARAM`）；严禁在 Actor 内部协议中使用 `OpType`/`CmdType` 聚合多操作大 `switch`，每个操作必须对应独立一对 `<Action>Ask` / `<Action>Answer`。
   - **三级注释与步骤注释风格**：类/结构体/接口使用 `/*\n描述\n*/`；方法与函数使用 `/*\n功能: MethodName 描述\n*/`；结构体成员、依赖注入字段与 `const` 常量均使用行尾 `//描述`；复杂流程按 `// 1. ...`、`// 2. ...` 分步注释。
