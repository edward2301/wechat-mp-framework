# WeChat MP Framework 架构设计

本文档面向开发者，详细介绍系统的技术架构、模块设计和关键实现。

---

## 一、系统架构概览

```
┌──────────────────────────────────────────────────────────────────┐
│                     微信服务器 (消息推送 / 事件通知)                  │
└──────────────────────────────┬───────────────────────────────────┘
                               │ POST / GET
                               ▼
┌──────────────────────────────────────────────────────────────────┐
│                      WeChat MP Framework                         │
│                      (Beego v2, :8080)                          │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │ HTTP Server  │  │  WebSocket   │  │   Cron Scheduler      │   │
│  │ (REST API)   │  │ (实时推送)   │  │  (robfig/cron v3)     │   │
│  └──────┬───────┘  └──────┬───────┘  └──────────────────────┘   │
│         │                 │                                       │
│  ┌──────┴─────────────────┴──────────────────────────────────┐   │
│  │                    Middleware Chain                       │   │
│  │  Recovery → CORS → SecurityHeaders → RequestTimer        │   │
│  │  → RequestLogger → Auth                                  │   │
│  └──────────────────────────┬───────────────────────────────┘   │
│                             │                                   │
│  ┌──────────────┐  ┌───────┴───────┐  ┌────────────────────┐   │
│  │  API Handler │  │   Services    │  │  Internal Modules   │   │
│  │  (api/)      │──│  (services/)  │──│  (internal/wechat/) │   │
│  └──────────────┘  └───────────────┘  └────────────────────┘   │
│                             │                                   │
│  ┌─────────┬─────────┬─────┴─────┬─────────┬─────────┐        │
│  ▼         ▼         ▼           ▼         ▼         ▼        │
│ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐        │
│ │Cache │ │RMQ   │ │RMQ   │ │PgSQL │ │MinIO │ │Perm  │        │
│ │Redis │ │Pub   │ │Sub   │ │      │ │      │ │      │        │
│ │ DB:0 │ │Pool  │ │(独立)│ │      │ │      │ │      │        │
│ └──────┘ └──────┘ └──────┘ └──────┘ └──────┘ └──────┘        │
└──────────────────────────────────────────────────────────────────┘
```

---

## 二、启动序列

```
1. InitConfig()                 - 初始化日志系统（从 app.conf 加载）
2. initAccountType()            - 初始化微信账号类型（service/subscription）
3. cache.InitRedis()            - Redis 连接池（必需，DB:0）
4. database.InitDatabase()      - PostgreSQL + ORM（必需）
5. mq.GetMQService()            - MQ 模块初始化（Pub/Sub 发布订阅）
   ├─ 发布 Channel 池           - amqp.Channel 池化（Publisher Confirms）
   └─ 消费者                   - 独占 Queue 绑定 + 手动 ACK
6. storage.GetStorageService()   - MinIO 客户端（必需）
7. cron.GetCronService()        - 获取定时任务调度器（受 cron_enabled 控制）
8. wechat.InitFromConfig()      - 加载微信配置（AppID/Secret/Token/AESKey）
9. cronSvc.Start()              - 启动定时任务（仅 cron_enabled=true 时）
10. go gracefulShutdown()        - 启动优雅关闭监听（SIGINT/SIGTERM）
11. web.Run()                    - 启动 Beego HTTP 服务器 (:8080)
```

**优雅关闭顺序**：停止 Cron → 停止 MQ → 关闭 Redis → 退出进程

### 服务依赖关系

| 服务 | 类型 | 说明 |
|------|------|------|
| Redis | **必需** | 提供缓存、Session、Token、Sparkline 实时数据采集，初始化失败程序终止 |
| PostgreSQL | **必需** | 提供数据持久化功能，初始化失败程序终止 |
| MinIO | **必需** | 提供对象存储功能，初始化失败程序终止 |
| RabbitMQ | 可选 | 消息队列（Topic Exchange），初始化失败仅记录日志 |
| Cron | 可选 | 定时任务调度，Start/Stop 由 `main.go` 显式控制 |

---

## 三、分层架构

```
┌──────────────────────────────────────────────────┐
│  api/          → Handler 层                       │
│                  接收请求、参数校验、调用 Service    │
├──────────────────────────────────────────────────┤
│  services/     → Service 层                       │
│                  基础设施服务（缓存/DB/MQ/存储等）  │
├──────────────────────────────────────────────────┤
│  internal/     → 内部模块                          │
│                  微信业务逻辑（用户/菜单/模板等）    │
│  models/       → Model 层                         │
│                  数据模型、ORM 定义                 │
├──────────────────────────────────────────────────┤
│  pkg/          → 公共包                           │
│                  JWT/日志/加密/工具函数             │
└──────────────────────────────────────────────────┘
```

### 3.1 Services 层

| 服务 | 包路径 | 功能 | 文件 |
|------|--------|------|------|
| AuthService | `services/auth/` | JWT 认证 + SSO 单点登录（互踢模式），设备/IP 绑定 | `auth_service.go` |
| CacheService | `services/cache/` | Redis 连接池（DB:0）+ 结构化存储 + Sparkline 实时数据采集 | `cache_service.go`, `redis_storage.go`, `sparkline.go` |
| DatabaseService | `services/database/` | PostgreSQL ORM 初始化 + 模型注册 + GetORM() | `database_service.go` |
| PermissionService | `services/permission/` | RBAC 权限管理（三级缓存：内存→Redis→DB） | `permission_service.go` |
| MQService | `services/mq/` | RabbitMQ Topic Exchange 发布订阅 | `mq_service.go`, `mq_core.go`, `mq_pubsub.go`, `mq_metrics.go`, `mq_constants.go` |
| StorageService | `services/storage/` | MinIO 客户端 + 连接监控/自动重连/健康检查 | `storage_service.go`, `storage_monitor.go` |
| CronService | `services/cron/` | robfig/cron/v3 定时调度，分布式锁，暂停/恢复/手动触发/动态调度 | `cron_service.go` |
| WechatCoreService | `services/wechat_core/` | 微信消息处理、AccessToken 管理、加解密、回复构建 | `wechat_service.go`, `api_client.go`, `crypto.go`, `message_handler.go`, `event_handler.go`, `reply_builder.go` |

#### Cache 子模块

| 文件 | 功能 |
|------|------|
| `cache_service.go` | Redis 连接池管理，Get/Set/Delete 基础操作 |
| `redis_storage.go` | Redis 结构化存储：菜单/模板/素材/OAuth/位置/会话/Sparkline |
| `sparkline.go` | 实时数据采集与广播（6 个维度：api/db/mq/wechat/text、小时级计数） |

#### MQ 子模块

| 文件 | 功能 |
|------|------|
| `mq_service.go` | 入口：Routing Key 常量、Publish 方法（Publisher Confirms）、Handler 注册 |
| `mq_core.go` | 核心结构体、RabbitMQ 连接/自动重连、Exchange 声明、发布 Channel 池 |
| `mq_pubsub.go` | RabbitMQ 消费者（独占 Queue 绑定、手动 ACK、QoS Prefetch） |
| `mq_metrics.go` | 消息发布与连接池指标统计 |
| `mq_constants.go` | Exchange/Queue/消费者常量定义 |

### 3.2 API Handler 层

| Handler | 包路径 | 路由前缀 | 说明 |
|---------|--------|----------|------|
| APIHandler | `api/common/` | `/`, `/index`, `/admin`, `/console` | 首页/管理页面 |
| ConsoleHandler | `api/common/` | `/ws/console`, `/ws/status` | WebSocket 实时推送 |
| PushHandler | `api/common/` | `/ws/push/template` | WebSocket 模板推送 |
| AuthHandler | `api/auth/` | `/auth/*` | 注册/登录/登出/资料 |
| WechatHandler | `api/wechat/` | `/wechat`, `/wechat/config`, `/wechat/health` | 微信消息入口 |
| SettingsHandler | `api/settings/` | `/wechat/settings/*` | 基础设置（API 密钥/白名单/回调 IP/证书） |
| MenuHandler | `api/menu/` | `/wechat/menu/*` | 自定义菜单 CRUD 与发布 |
| UserHandler | `api/user/` | `/wechat/users/*`, `/wechat/tags/*` | 用户管理 + 标签管理 |
| TemplateHandler | `api/template/` | `/wechat/template/*`, `/wechat/templates/*` | 模板消息 |
| SubscribeHandler | `api/subscribe/` | `/wechat/subscribe/*` | 订阅通知 |
| KeywordHandler | `api/keyword/` | `/wechat/keywords/*` | 关键词回复 |
| AutoReplyHandler | `api/autoreply/` | `/wechat/autoreply` | 自动回复规则 |
| MediaHandler | `api/media/` | `/wechat/media/*` | 素材管理 |
| DraftHandler | `api/draft/` | `/wechat/draft/*` | 草稿管理 |
| PublishHandler | `api/publish/` | `/wechat/publish/*` | 发布能力 |
| ProductCardHandler | `api/productcard/` | `/wechat/productcard` | 商品卡片 |
| CommentHandler | `api/comment/` | `/wechat/comment/*` | 留言管理 |
| MassHandler | `api/mass/` | `/wechat/mass/*` | 群发消息 |
| CustomServiceHandler | `api/customservice/` | `/wechat/customservice/*` | 客服管理 |
| QRCodeHandler | `api/qrcode/` | `/wechat/qrcode/*` | 二维码管理 |
| QRCodeJumpHandler | `api/qrcodejump/` | `/wechat/qrcodejump/*` | 扫二维码跳转小程序 |
| ShortLinkHandler | `api/shortlink/` | `/wechat/shortlink/*` | 短链 |
| OAuthHandler | `api/oauth/` | `/wechat/oauth/*` | 网页授权 |
| JSSDKHandler | `api/jssdk/` | `/wechat/jssdk/*` | JS-SDK 签名 |
| AIHandler | `api/ai/` | `/wechat/ai/*` | AI 开放接口（翻译/语音识别） |
| OCRHandler | `api/ocr/` | `/wechat/ocr/*` | OCR 识别（身份证/银行卡/营业执照等 7 类） |
| ImageHandler | `api/image/` | `/wechat/image/*` | 图像处理（裁剪/扫码识别） |
| StoreHandler | `api/store/` | `/wechat/store/*` | 门店小程序 |
| InvoiceHandler | `api/invoice/` | `/wechat/invoice/*` | 电子发票 |
| NonTaxHandler | `api/nontax/` | `/wechat/nontax/*` | 非税票据 |
| MarketCodeHandler | `api/marketcode/` | `/wechat/marketcode/*` | 一物一码 |
| MedicalHandler | `api/medical/` | `/wechat/medical/*` | 就医助手 |
| LocationHandler | `api/location/` | `/wechat/location/*` | 地理位置 |
| ConversationHandler | `api/conversation/` | `/wechat/conversation/*` | 对话会话/消息/异常 |
| ServerHandler | `api/wechat/` | `/wechat/server/*` | 服务器 IP 管理 |
| StatisticsHandler | `api/statistics/` | `/wechat/statistics/*` | 数据统计（基础/高级/图表/实时/导出） |
| CardHandler | `api/card/` | `/wechat/card/*` | 卡券管理 |
| PayHandler | `api/pay/` | `/wechat/pay/*` | 微信支付（统一下单/退款/企业付款/分账） |
| StorageHandler | `api/storage/` | `/storage/*` | MinIO 存储管理 |
| SystemHandler | `api/system/` | `/system/*` | 系统监控（信息/状态/Cron/指标/报警） |
| AdminUserHandler | `api/admin/` | `/admin/*` | 管理员用户/角色/权限管理 |
| AdminPermHandler | `api/admin/` | `/admin/*` | 权限管理 |

### 3.3 Internal 模块

#### internal/wechat/ — 微信业务服务

| 模块 | 路径 | 功能 |
|------|------|------|
| config | `internal/wechat/config.go` | 微信配置管理（AppID/Secret/Token/签名验证/Nonce 生成） |
| account_type | `internal/wechat/account_type.go` | 账号类型管理（服务号/订阅号功能权限矩阵） |
| user | `internal/wechat/user/` | 用户管理（信息/标签/黑名单/统计）+ 标签服务 |
| menu | `internal/wechat/menu/` | 菜单管理（CRUD/发布/个性化/类型校验） |
| template | `internal/wechat/template/` | 模板消息（模板管理/发送/本地记录） |
| subscribe | `internal/wechat/subscribe/` | 订阅通知（模板管理/发送） |
| keyword | `internal/wechat/keyword/` | 关键词回复（CRUD/匹配测试/批量操作） |
| autoreply | `internal/wechat/autoreply/` | 自动回复规则 |
| media | `internal/wechat/media/` | 素材管理（上传/下载/同步/搜索/类型） |
| draft | `internal/wechat/draft/` | 草稿管理 |
| publish | `internal/wechat/publish/` | 发布能力 |
| productcard | `internal/wechat/productcard/` | 商品卡片 |
| comment | `internal/wechat/comment/` | 留言管理（精选/回复/开启关闭） |
| mass | `internal/wechat/mass/` | 群发消息（按标签/按用户/预览/速度控制） |
| customservice | `internal/wechat/customservice/` | 客服管理（账号/在线状态/聊天记录） |
| qrcode | `internal/wechat/qrcode/` | 二维码（临时/永久/统计/扫码日志） |
| qrcodejump | `internal/wechat/qrcodejump/` | 扫二维码跳转小程序 |
| shortlink | `internal/wechat/shortlink/` | 短链转换 |
| oauth | `internal/wechat/oauth/` | 网页授权（静默/用户授权/PC 登录） |
| jssdk | `internal/wechat/jssdk/` | JS-SDK 签名配置 |
| location | `internal/wechat/location/` | 地理位置（最新/历史/附近搜索） |
| server | `internal/wechat/server/` | 微信服务器 IP 管理 |
| statistics | `internal/wechat/statistics/` | 数据统计（基础/高级/对比/留存/图表/导出/实时） |
| conversation | `internal/wechat/conversation/` | 对话会话（会话/消息/异常/分配/搜索/导出） |
| card | `internal/wechat/card/` | 卡券管理（创建/查询/删除/核销） |
| pay | `internal/wechat/pay/` | 微信支付（统一下单/退款/企业付款/分账/签名） |
| ai | `internal/wechat/ai/` | AI 开放接口（翻译/语音识别） |
| ocr | `internal/wechat/ocr/` | OCR 识别（身份证/银行卡/营业执照等 7 类） |
| image | `internal/wechat/image/` | 图像处理（智能裁剪/扫码识别） |
| store | `internal/wechat/store/` | 门店小程序（创建/查询/审核/类目） |
| invoice | `internal/wechat/invoice/` | 电子发票（创建/查询/PDF/卡片管理） |
| nontax | `internal/wechat/nontax/` | 非税票据 |
| marketcode | `internal/wechat/marketcode/` | 一物一码（创建/规则/统计） |
| medical | `internal/wechat/medical/` | 就医助手（医院/科室/医生查询） |
| settings | `internal/wechat/settings/` | 基础设置（API 密钥/白名单/证书管理） |

#### internal/database/ — 数据库抽象层

| 文件 | 功能 |
|------|------|
| `orm.go` | 数据库操作抽象接口（超时控制/重试/连接检测） |

### 3.4 公共包 (pkg/)

| 包 | 文件 | 功能 |
|----|------|------|
| `pkg/jwt` | `jwt.go`, `errors.go` | JWT Token 生成与验证（HS256，24h 过期），支持 SSO Token 版本号 |
| `pkg/log` | `log.go` | 结构化日志模块（~1544 行），多级别/异步/轮转/分离，支持性能追踪器、请求追踪上下文传播 |
| `pkg/crypto` | `crypto.go` | 加密工具：MD5、SHA256、HMAC-SHA256、加盐哈希、常量时间比较 |
| `pkg/response` | `response.go` | 统一 JSON 响应结构 `Response{Code, Message, Data}` + `PageData` |
| `pkg/utils` | `config.go`, `time.go` | 配置读取缓存层（Beego Config + 环境变量）、微信签名生成、SHA1 |

---

## 四、模块交互设计

### 4.1 消息队列 (MQ)

#### RabbitMQ 架构

系统 MQ 基于 **RabbitMQ Topic Exchange** 实现，使用以下架构：

| 组件 | 说明 | 配置前缀 |
|------|------|----------|
| Cache Redis | DB:0，通用缓存、Session、Token、Sparkline 存储 | `redis_*` |
| RabbitMQ Exchange | `wechat.mp`，topic 类型，持久化 | `rabbitmq_*` |
| 发布 Channel 池 | 池化 AMQP Channel，Publisher Confirms | `rabbitmq_pool_*` |
| 消费者 Channel | 每 Routing Key 独占，手动 ACK，自动重连 | — |

#### Routing Key 划分（Topic Exchange）

| Routing Key | 用途 | AMQP Pattern |
|-------------|------|--------------|
| `wechat.msg.text` | 文本消息通知 | `wechat.msg.*` |
| `wechat.msg.image` | 图片消息通知 | `wechat.msg.*` |
| `wechat.msg.voice` | 语音消息通知 | `wechat.msg.*` |
| `wechat.msg.video` | 视频消息通知 | `wechat.msg.*` |
| `wechat.event.subscribe` | 关注事件通知 | `wechat.event.*` |
| `wechat.event.unsubscribe` | 取消关注事件通知 | `wechat.event.*` |
| `wechat.event.click` | 菜单点击事件通知 | `wechat.event.*` |

#### RabbitMQ 核心特性

| 特性 | 说明 |
|------|------|
| **Exchange 类型** | Topic（支持通配符路由：`*` 匹配一个词，`#` 匹配零或多个词） |
| **消息持久化** | `DeliveryMode=2`，消息写入磁盘，Broker 重启后不丢失 |
| **Publisher Confirms** | 发布确认机制，异步等待 Broker ACK |
| **手动 ACK** | 消费者处理成功后显式 `Ack(false)`，失败可 `Nack(false, true)` 重新入队 |
| **QoS Prefetch** | 默认 10，控制消费者并发处理消息数 |
| **自动重连** | 连接断开自动重连，指数退避 + 随机抖动防雷群 |
| **独占 Queue** | 每个消费者独占 Queue，退出后自动清理，天然负载均衡 |

### 4.2 消息处理流程

```
GET  /wechat     → 验证签名（SHA1 常量时间比较）→ 返回 echostr
POST /wechat     → 验证签名 → 解析/解密 XML（AES-256-CBC）→ 同步处理（HandleMessage）
                   → 构建回复 XML → 加密(安全模式) → 返回

同步处理内部流程：
  微信服务器 POST XML → WechatCoreService → 解析消息类型(8种)/事件类型(8种)
    → Pub/Sub PUBLISH（异步通知）→ 构建被动回复 → 返回 XML
```

**注意**：微信消息当前走**同步处理**流程，5 秒内必须返回回复。Pub/Sub Channel 仅用于异步通知类场景。

### 4.3 数据同步模式

所有业务模块（用户、标签、黑名单、素材、菜单、模板等）采用**同步模式**：

```
Handler → 调微信 API → 成功 → 写 Redis/DB（本地缓存）
                  └── 失败 → 返回错误，用户重试
```

此模式适用场景：数据量小、低频操作、最终一致性、同步失败直接返回错误方便排查。

### 4.4 Sparkline 实时数据采集

6 个维度的小时级操作计数，通过 Redis 存储 + WebSocket 实时广播：

| Spark Key | 维度 | 说明 |
|-----------|------|------|
| `spark:api` | API 调用 | 每个 HTTP 请求计数 |
| `spark:db` | 数据库操作 | 每次 `GetORM()` 调用计数 |
| `spark:mq` | MQ 消息 | 每次 `PUBLISH` 命令计数 |
| `spark:wechat` | 微信业务 | 每次微信 API 调用计数 |
| `spark:text` | 文本消息 | 每次文本消息处理计数 |
| `spark:ws` | WebSocket | WebSocket 连接/消息计数 |

---

### 4.5 对象存储 (MinIO)

#### Bucket 划分

| Bucket | 用途 | 配置项 |
|--------|------|--------|
| `wechat-media` | 微信消息媒体文件 | `minio_bucket_media` |

#### 核心方法

```go
storage := storage.GetStorageService()

// 上传文件
url, err := storage.UploadBytes("wechat-media", "path/to/file.jpg", data, "image/jpeg")

// 生成预签名 URL（默认 7 天有效期）
presignedURL, err := storage.GetPresignedURL("wechat-media", "path/to/file.jpg", 7*24*time.Hour)

// 下载文件
data, err := storage.DownloadFile("wechat-media", "path/to/file.jpg")

// 健康检查
err := storage.HealthCheck()
```

#### 连接监控 (StorageMonitor)

- 后台 goroutine 定期健康检查
- 自动重连与恢复
- 连接状态上报到 Redis

---

### 4.6 定时任务 (Cron)

#### 默认定时任务

| 任务名称 | Cron 表达式 | 说明 |
|----------|-------------|------|
| `sync-user-info` | `0 0 * * * *` | 每小时整点同步用户信息（增量） |
| `cleanup-expired-media` | `0 1 1 * * *` | 每日凌晨 1 点 1 分清理过期媒体 |
| `health-check` | `0 * * * * *` | 每分钟系统健康检查 |

#### 高级特性

- **分布式锁**：Redis NX 模式，保证定时任务在多实例部署时仅一个实例执行
- **暂停/恢复**：`PauseTask`/`ResumeTask`
- **手动触发**：`POST /system/cron/:name`
- **动态调度**：`POST /system/cron/:name/schedule` 修改 cron 表达式
- **心跳保活**：健康检查心跳，超时自动报警

#### 管理 API

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/system/cron` | 获取任务列表 |
| POST | `/system/cron/:name` | 手动触发任务 |
| POST | `/system/cron/:name/pause` | 暂停任务 |
| POST | `/system/cron/:name/resume` | 恢复任务 |
| POST | `/system/cron/:name/schedule` | 更新调度表达式 |
| POST | `/system/cron/:name/description` | 更新描述 |

---

### 4.7 WebSocket 实时通信

#### 连接端点

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/ws/console` | 运营控制台实时消息推送 |
| GET | `/ws/status` | WebSocket 服务状态查询 |
| POST | `/ws/push/template` | 推送模板消息状态 |

#### 消息格式

```json
{
  "type": "message|event|system|sparkline",
  "data": {
    "msg_type": "text",
    "from_user": "oABC123",
    "content": "Hello",
    "timestamp": 1704067200
  }
}
```

---

## 五、目录结构

```
wechat-mp-framework/
├── main.go                          # 应用入口（启动序列 + 优雅关闭）
├── go.mod / go.sum                  # 依赖管理（Go 1.25+）
├── conf/
│   └── app.conf                     # Beego 配置文件（INI 格式）
├── routers/                         # 路由定义（3 个文件）
│   ├── router.go                    # 主路由：init()、全局中间件、StaticDir
│   ├── system.go                    # 系统路由：Auth/Admin/Storage/System/WebSocket/RESTful
│   └── wechat.go                    # 微信路由：30+ 功能模块全部子路由
├── api/                             # HTTP Handler 层（32 个模块）
│   ├── common/                      # 基础组件
│   │   ├── base.go                  # BaseHandler（统一响应/分页/日志/Token提取/账号检查）
│   │   ├── response.go              # APIHandler（首页/控制台页面）
│   │   └── websocket.go             # ConsoleHandler + PushHandler + WSClientManager
│   ├── middleware/                   # 中间件（4 个文件）
│   │   ├── auth.go                  # Auth/OptionalAuth/RequireRole
│   │   ├── middleware.go            # Chain/RequestLogger/RequestID
│   │   ├── permission.go            # 权限验证中间件
│   │   └── recovery.go              # Recovery/CORS/SecurityHeaders/RequestTimer
│   ├── dto/                         # 通用 DTO
│   │   ├── common.go                # PageRequest/PageResponse/IDRequest/StatsResponse
│   │   └── errors.go                # 统一错误码 + WechatAPIError 安全错误类型
│   ├── auth/                        # 认证（handler.go + dto.go）
│   ├── wechat/                      # 微信消息入口 + 服务器 IP（handler.go + dto.go）
│   ├── settings/                    # 基础设置（handler.go + dto.go）
│   ├── menu/                        # 菜单管理（handler.go + dto.go）
│   ├── user/                        # 用户管理（handler.go + dto.go）
│   ├── template/                    # 模板消息（handler.go + dto.go）
│   ├── subscribe/                   # 订阅通知（handler.go + dto.go）
│   ├── keyword/                     # 关键词回复（handler.go + dto.go）
│   ├── autoreply/                   # 自动回复（handler.go + dto.go）
│   ├── media/                       # 素材管理（handler.go + dto.go）
│   ├── draft/                       # 草稿管理（handler.go + dto.go）
│   ├── publish/                     # 发布能力（handler.go + dto.go）
│   ├── productcard/                 # 商品卡片（handler.go + dto.go）
│   ├── comment/                     # 留言管理（handler.go + dto.go）
│   ├── mass/                        # 群发消息（handler.go + dto.go）
│   ├── customservice/               # 客服管理（handler.go + dto.go）
│   ├── qrcode/                      # 二维码（handler.go + dto.go）
│   ├── qrcodejump/                  # 扫二维码跳转小程序（handler.go + dto.go）
│   ├── shortlink/                   # 短链（handler.go + dto.go）
│   ├── oauth/                       # 网页授权（handler.go + dto.go）
│   ├── jssdk/                       # JS-SDK（handler.go + dto.go）
│   ├── ai/                          # AI 接口（handler.go + dto.go）
│   ├── ocr/                         # OCR 识别（handler.go + dto.go）
│   ├── image/                       # 图像处理（handler.go + dto.go）
│   ├── store/                       # 门店小程序（handler.go + dto.go）
│   ├── invoice/                     # 电子发票（handler.go + dto.go）
│   ├── nontax/                      # 非税票据（handler.go + dto.go）
│   ├── marketcode/                  # 一物一码（handler.go + dto.go）
│   ├── medical/                     # 就医助手（handler.go + dto.go）
│   ├── location/                    # 地理位置（handler.go + dto.go）
│   ├── conversation/                # 对话服务（handler.go + dto.go）
│   ├── statistics/                  # 数据统计（handler.go + dto.go）
│   ├── card/                        # 卡券管理（handler.go + dto.go）
│   ├── pay/                         # 微信支付（handler.go + dto.go）
│   ├── storage/                     # 存储管理（handler.go + dto.go）
│   ├── system/                      # 系统监控（handler.go + dto.go）
│   └── admin/                       # 管理员后台（user_handler.go + permission_handler.go + dto.go）
├── services/                        # Service 层（基础设施，8 个子模块）
│   ├── auth/
│   │   └── auth_service.go          # JWT + SSO 认证
│   ├── cache/
│   │   ├── cache_service.go         # Redis 连接池 + 基础操作
│   │   ├── redis_storage.go         # Redis 结构化存储
│   │   └── sparkline.go             # 实时数据采集与广播
│   ├── database/
│   │   └── database_service.go      # PostgreSQL 初始化 + ORM 模型注册
│   ├── permission/
│   │   └── permission_service.go     # RBAC 权限管理（三级缓存）
│   ├── mq/
│   │   ├── mq_service.go            # 入口：Routing Key 常量/Publish（Publisher Confirms）/Handler 注册
│   │   ├── mq_core.go              # 核心结构体/RabbitMQ 连接/自动重连/Exchange 声明/发布 Channel 池
│   │   ├── mq_pubsub.go             # RabbitMQ 消费者（独占 Queue/手动 ACK/QoS Prefetch）
│   │   ├── mq_metrics.go            # 消息发布与连接池指标
│   │   └── mq_constants.go          # Exchange/Queue/消费者常量
│   ├── storage/
│   │   ├── storage_service.go       # MinIO 客户端
│   │   └── storage_monitor.go       # 连接监控/自动重连
│   ├── cron/
│   │   └── cron_service.go          # 定时任务调度器
│   └── wechat_core/
│       ├── wechat_service.go        # 微信核心服务
│       ├── api_client.go            # AccessToken 管理/HTTP 封装
│       ├── crypto.go                # AES-256-CBC 加解密
│       ├── message_handler.go       # 消息处理器（8 种消息类型）
│       ├── event_handler.go         # 事件处理器（关注/取关/扫码/菜单/位置等）
│       └── reply_builder.go         # 被动回复 XML 构建器
├── internal/                        # 内部业务模块
│   ├── database/
│   │   └── orm.go                  # 数据库操作抽象层
│   └── wechat/
│       ├── config.go                # 微信配置 + 签名验证
│       ├── account_type.go         # 服务号/订阅号功能权限矩阵
│       ├── ai/service.go            # AI 服务（翻译/语音识别）
│       ├── autoreply/service.go     # 自动回复
│       ├── card/service.go          # 卡券
│       ├── comment/service.go       # 留言
│       ├── conversation/service.go  # 会话/消息/异常
│       ├── draft/service.go         # 草稿
│       ├── image/service.go         # 图像处理
│       ├── invoice/service.go       # 发票
│       ├── jssdk/service.go         # JS-SDK
│       ├── keyword/service.go       # 关键词回复
│       ├── location/service.go      # 地理位置
│       ├── marketcode/service.go    # 一物一码
│       ├── mass/service.go          # 群发消息
│       ├── media/service.go         # 素材
│       ├── medical/service.go       # 就医
│       ├── menu/service.go          # 菜单
│       ├── nontax/service.go        # 非税票据
│       ├── oauth/service.go         # OAuth
│       ├── ocr/service.go           # OCR
│       ├── pay/service.go + sign.go # 支付 + 签名
│       ├── productcard/service.go   # 商品卡片
│       ├── publish/service.go       # 发布
│       ├── qrcode/service.go        # 二维码
│       ├── qrcodejump/service.go    # 扫一扫跳转
│       ├── server/service.go        # 服务器 IP
│       ├── settings/service.go      # 基础设置
│       ├── shortlink/service.go     # 短链
│       ├── statistics/              # 统计（service.go + service_advanced.go + types.go）
│       ├── store/service.go         # 门店
│       ├── subscribe/service.go     # 订阅通知
│       ├── template/service.go      # 模板消息
│       └── user/service.go + stat.go # 用户 + 统计
├── models/                          # 数据模型层
│   ├── base.go                     # BaseModel + User
│   ├── permission.go               # Role + Permission + RolePermission + UserRole + RoutePermission
│   ├── wechat_user.go              # WechatUserInfo + WechatUserTag + WechatUserTagRelation + WechatUserStatDaily
│   ├── wechat_message.go          # WechatMessage + WechatReplyMessage
│   ├── menu.go                     # WechatMenu + MenuButton + MenuRequest
│   ├── template.go                 # WechatTemplate + WechatTemplateMessage + SendRequest
│   ├── material.go                 # Material
│   ├── keyword_reply.go            # KeywordReply
│   ├── mass_send.go                # MassSendRecord
│   ├── conversation.go             # ConversationSession + ConversationMessage + ConversationException
│   ├── wechat_card.go              # WechatCard
│   ├── wechat_pay_order.go         # WechatPayOrder
│   ├── wechat_pay_transfer.go      # WechatPayTransfer
│   ├── wechat_pay_profit_sharing.go # WechatPayProfitSharing
│   └── wechat_extra.go             # QRCode + QRCodeScanLog + OAuthState + UserLocation + ServerIP
├── pkg/                             # 公共包
│   ├── crypto/crypto.go            # 加密工具
│   ├── jwt/jwt.go + errors.go      # JWT Token
│   ├── log/log.go                  # 结构化日志（~1544行）
│   ├── response/response.go        # 统一响应
│   └── utils/config.go + time.go   # 配置 + 时间工具
├── sql/
│   └── init_database.sql           # 数据库初始化脚本
├── static/                          # 前端静态资源
│   ├── index.html / admin.html     # 页面入口
│   ├── css/                        # 29 个样式文件
│   ├── js/                         # 主 JS + 17 个模块 JS
│   ├── img/                        # 图片资源
│   └── templates/                  # 布局 + 组件 + 页面模板
├── tests/
│   └── api_test.sh                 # API 测试脚本
└── logs/                            # 日志输出目录
```

---

## 六、数据模型

### 6.1 基础模型

所有业务模型嵌入 `BaseModel`：

```go
type BaseModel struct {
    ID        int64     `json:"id" orm:"column(id);auto"`
    CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
    UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}
```

### 6.2 ORM 注册模型列表

以下模型注册在 `services/database/database_service.go` 的 `RegisterModels()` 中：

| 模型 | 表名 | 说明 |
|------|------|------|
| User | `users` | 系统用户（SHA256 + Salt） |
| Role | `roles` | 角色 |
| Permission | `permissions` | 权限 |
| RolePermission | `role_permissions` | 角色-权限关联 |
| UserRole | `user_roles` | 用户-角色关联 |
| RoutePermission | `route_permissions` | 路由权限 |
| WechatUserInfo | `wechat_user_info` | 微信用户信息（OpenID/UnionID/头像/标签等） |
| WechatUserTag | `wechat_user_tag` | 用户标签（ID 与微信一致，非自增） |
| WechatUserTagRelation | `wechat_user_tag_relation` | 用户-标签关联 |
| WechatUserStatDaily | `wechat_user_stat_daily` | 用户日统计数据 |
| WechatMessage | `wechat_message` | 消息记录 |
| WechatReplyMessage | `wechat_reply_message` | 回复消息记录 |
| WechatTemplateMessage | `wechat_template_message` | 模板消息发送记录 |
| ConversationSession | `wechat_conversation_session` | 对话会话（双写：Redis + PostgreSQL） |
| ConversationMessage | `wechat_conversation_message` | 对话消息（双写） |
| ConversationException | `wechat_conversation_exception` | 对话异常 |
| MassSendRecord | `wechat_mass_send_record` | 群发消息记录 |
| WechatCard | `wechat_card` | 微信卡券 |
| WechatPayOrder | `wechat_pay_order` | 支付订单 |
| WechatPayTransfer | `wechat_pay_transfer` | 企业付款记录 |
| WechatPayProfitSharing | `wechat_pay_profit_sharing` | 分账记录 |
| QRCode | `wechat_qrcode` | 永久二维码（临时二维码仅 Redis） |
| QRCodeScanLog | `wechat_qrcode_scan_log` | 二维码扫码日志 |

**备注**：
- 用户位置（UserLocation）双写策略：Redis 保存最新位置（TTL 90 天），PostgreSQL（wechat_user_location）持久化历史记录
- OAuthState 由 OAuth 服务自行管理
- ServerIP 由服务器 IP 服务自行管理
- WechatTemplate / WechatMenu / Material / KeywordReply 等模型在 models/ 中定义，但未注册到 ORM（数据管理走微信 API + Redis）

---

## 七、中间件链

```
Recovery → CORS → SecurityHeaders → RequestTimer → RequestLogger → Auth(可选)
```

| 中间件 | 文件 | 功能 |
|--------|------|------|
| Recovery | `api/middleware/recovery.go` | Panic 恢复，返回 500 JSON |
| CORS | `api/middleware/recovery.go` | Access-Control-Allow-Origin: *，Max-Age: 86400 |
| SecurityHeaders | `api/middleware/recovery.go` | X-Content-Type-Options: nosniff, X-Frame-Options: DENY, HSTS, XSS-Protection |
| RequestTimer | `api/middleware/recovery.go` | 请求计时开始 |
| RequestLogger | `api/middleware/middleware.go` | 请求入口日志 + X-Request-ID |
| Auth | `api/middleware/auth.go` | Bearer Token 认证（提取 → 验证 → 存入 Context） |
| OptionalAuth | `api/middleware/auth.go` | 可选认证，Token 有效才存入 |
| RequireRole | `api/middleware/auth.go` | 角色验证 |

### 认证跳过路径

Auth 中间件对以下路径前缀跳过认证：

```
/wechat, /auth/login, /auth/register, /console, /static, /api/users
```

匹配方式：`strings.HasPrefix(path, skipPath)`

### Context Keys

| Key | 说明 |
|-----|------|
| `auth_token` | 认证 Token |
| `auth_user` | 认证用户对象 |
| `request_id` | 请求追踪 ID |

---

## 八、认证与安全

### 8.1 JWT + SSO 认证流程

```
Register/Login → 生成 JWT (HS256, 24h) → Token 元数据存 Redis → 返回 Token
    ↓
客户端请求 Authorization: Bearer <token>
    ↓
VerifyToken → 查 Redis 黑名单 → JWT 解析验证 → Token 版本号检查 → 设备/IP 绑定检查
```

### 8.2 SSO 单点登录

- 每用户最大 1 个会话（互踢模式）
- Token 重用窗口：30 秒
- 设备指纹绑定强度：`strict`（strict/medium/loose）
- Token 最大年龄：24 小时
- 最小刷新间隔：5 分钟
- 单 IP 最大 Token 数：10

### 8.3 安全措施

| 措施 | 实现 |
|------|------|
| 微信签名验证 | SHA1 常量时间比较 |
| 消息加解密 | AES-256-CBC（安全模式） |
| 密码存储 | SHA256 + Salt |
| 随机数生成 | `crypto/rand` |
| XML 安全 | 内容转义防注入 |
| 请求恢复 | Panic Recovery 中间件 |
| CORS | 全域名开放（生产环境需收紧） |
| 安全头 | nosniff/DENY/XSS-Protection/HSTS |
| Token 黑名单 | Redis 存储，登出时加入 |

---

## 九、统一响应与错误码

### 9.1 响应格式

```go
type Response struct {
    Code    int         `json:"code"`    // 0 = 成功
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

type PageData struct {
    List     interface{} `json:"list"`
    Total    int64       `json:"total"`
    Page     int         `json:"page"`
    PageSize int         `json:"page_size"`
}
```

### 9.2 错误码体系

| 范围 | 说明 | 示例 |
|------|------|------|
| 0 | 成功 | - |
| 400-499 | 客户端错误 | 400/BadRequest, 401/Unauthorized, 403/Forbidden, 404/NotFound, 405, 409, 410, 422, 429 |
| 500-599 | 服务端错误 | 500/InternalError, 501/NotImplemented, 503/ServiceUnavailable, 504/GatewayTimeout |
| 1000-1999 | 业务错误 | 1001/InvalidToken, 1002/TokenExpired, 1003/UserNotFound, 1004/UserExists, 1005/PasswordIncorrect, 1006/PermissionDenied |
| 2000-2999 | 微信业务错误 | 2001/WechatAPIError, 2002/AuthFailed, 2003/AccessTokenInvalid, 2004/MenuLimitExceeded, 2005/MediaUploadFailed, 2006/TemplateSendFailed, 2007/FeatureNotSupport |
| 3000-3999 | 参数校验错误 | 3001/MissingRequired, 3002/InvalidFormat, 3003/OutOfRange, 3004/TooLong, 3005/InvalidEnum |

### 9.3 WechatAPIError 安全错误类型

微信 API 调用错误使用专用的 `WechatAPIError` 类型，实现"日志详细/前端安全"策略：

- `Error()` 返回用户安全的消息，绝不暴露原始 errcode/errmsg
- 实现 `WechatAPIErrCodeGetter` 接口，日志系统通过 `errors.As` 提取原始码写入日志
- 提供 `ExtractWechatErrInfo()` 函数从 error 链中提取微信原生错误信息

---

## 十、BaseHandler 核心能力

嵌入 `web.Controller`，提供统一开发范式：

| 能力 | 方法 | 说明 |
|------|------|------|
| 统一响应 | `Success(data)`, `Fail(code, msg)`, `FailWithError(err)`, `SuccessMsg(msg)`, `SuccessPage(...)` | HTTP 状态码根据错误码自动映射 |
| JSON 解析 | `ParseJSON(v)`, `MustParseJSON(v)` | 自动去除 UTF-8 BOM，使用 Beego Validation 校验 |
| 分页参数 | `GetPageParams()`, `GetOffsetLimit()` | 默认 20 条，最大 100 条 |
| 路径参数 | `GetIDParam(name)` | 获取并验证路径 ID |
| 字符串参数 | `GetRequiredString(name)`, `GetOptionalString(name, default)` | 必填/可选字符串获取 |
| Token 提取 | `ExtractBearerToken()` | 从 Authorization 头提取 Bearer Token |
| 账号类型 | `CheckAccountType()`, `RequireServiceAccount(feature)`, `CheckPermission(perm)` | 区分服务号/订阅号功能权限 |
| 日志构建 | `LogBuilder` | 链式结构化日志（WithField/WithError/LogInfo/LogWarn/LogError） |
| 错误处理 | `HandleError(err, action)`, `FailFeatureNotSupported(feature)` | 统一错误处理（自动脱敏微信错误码） |
| 服务日志 | `LogServiceCall(service, method, input, output, err)` | 服务调用日志 |

---

## 十一、账号类型与功能权限

| 功能 | 服务号 | 订阅号 |
|------|--------|--------|
| 模板消息 | ✓ | ✗ |
| 订阅通知 | ✓ | ✗ |
| 网页授权 (OAuth) | ✓ | ✗ |
| 自定义菜单 | ✓ | ✓（仅基础类型） |
| 高级菜单类型 | ✓ | ✗ |
| 微信支付 | ✓ | ✗ |
| 数据统计报表 | ✓ | ✓ |
| 群发消息管理 | ✓ | ✗ |
| JS-SDK 集成 | ✓ | ✗ |
| 卡券管理 | ✓ | ✗ |
| 企业付款 | ✓ | ✗ |
| 分账管理 | ✓ | ✗ |
| 客服管理 | ✓ | ✗ |
| 用户管理 | ✓ | ✓ |
| 素材管理 | ✓ | ✓ |
| 关键词/自动回复 | ✓ | ✓ |
| 门店/发票/一物一码 | ✓ | ✗ |

**服务号允许的菜单类型**：click, view, miniprogram, media_id, view_limited, scancode_push, scancode_waitmsg, pic_sysphoto, pic_photo_or_album, pic_weixin, location_select

**订阅号允许的菜单类型**：click, view

---

## 十二、权限管理（RBAC）

### 三级缓存架构

```
请求 → 本地内存缓存（L1）→ Redis 缓存（L2）→ PostgreSQL 数据库（L3）
```

- **L1 本地内存**：最高性能，进程内直接访问，TTL 5 分钟自动刷新
- **L2 Redis**：跨实例共享，TTL 30 分钟
- **L3 PostgreSQL**：权威数据源，持久化存储

### 权限模型

- **Role**（角色）：管理员/编辑者/查看者等
- **Permission**（权限）：具体操作权限（如 `user:read`, `menu:create`）
- **RolePermission**：角色-权限关联
- **UserRole**：用户-角色关联
- **RoutePermission**：路由-权限关联（控制 API 访问）

---

## 十三、部署架构

### 单实例部署（推荐起步方案）

```
┌─────────────────────────────────┐
│         Nginx                   │
│    (反向代理 + SSL 终止)        │
└──────────────┬──────────────────┘
               │
               ▼
┌─────────────────────────────────┐
│   WeChat MP Framework           │
│   (单实例, :8080)               │
└───────┬───────┬───────┬────────┘
        │       │       │
        ▼       ▼       ▼
   ┌──────┐ ┌──────┐ ┌──────┐
   │Redis │ │PgSQL │ │MinIO │
   └──────┘ └──────┘ └──────┘
```

### 多实例部署

```
┌─────────────────────────────────┐
│         Nginx / 负载均衡器        │
└───────┬───────────┬─────────────┘
        │           │
        ▼           ▼
┌──────────┐  ┌──────────┐
│ 实例 1    │  │ 实例 2    │
│ (:8080)  │  │ (:8080)  │
└─────┬────┘  └─────┬────┘
      └──────┬───────┘
             │
    ┌────────┼────────┐
    ▼        ▼        ▼
┌──────┐ ┌──────┐ ┌──────┐
│Redis │ │PgSQL │ │MinIO │
└──────┘ └──────┘ └──────┘
```

> **注意**：微信消息接口要求 URL 验证，多实例部署需确保消息路由到同一实例或使用共享存储。

### 环境要求

| 组件 | 版本要求 | 必需 |
|------|----------|------|
| Go | 1.25+ | 是 |
| Redis | 6.0+ | 是 |
| PostgreSQL | 14+ | 是 |
| MinIO | 最新 | 是 |

---

## 十四、微信支付模块

### 14.1 配置

| 配置项 | 说明 |
|--------|------|
| `wechat_pay_appid` | 商户号绑定的 AppID |
| `wechat_pay_mchid` | 商户号（MchID） |
| `wechat_pay_apikey` | API 密钥（用于 MD5 签名） |
| `wechat_cert_path` | 商户证书路径（mTLS 用，PKCS12 转 PEM） |
| `wechat_key_path` | 商户证书密钥路径 |
| `wechat_pay_notify_url` | 支付回调通知地址 |

### 14.2 API 调用方式区分

| 方式 | 用途 | 请求地址 |
|------|------|----------|
| 普通 HTTP（`wechatPayPost`） | 统一下单、订单查询、关闭、分账查询、分账接收方管理 | `https://api.mch.weixin.qq.com/pay/*` |
| mTLS（`wechatPaySecurePost`） | 退款、企业付款、分账请求、分账回退 | `https://api.mch.weixin.qq.com/secapi/pay/*` 或 `mmpaymkttransfers/*` |

### 14.3 支付签名（PaySign）

默认使用 MD5 签名算法（也支持 HMAC-SHA256），参与签名字段按字典序排序，拼接 `key=APIKey` 后计算签名大写。

```go
// internal/wechat/pay/sign.go
func BuildPaySignString(params map[string]string) string
func VerifyPaySign(sign string, params map[string]string) bool
```

### 14.4 PayService 方法一览

| 方法 | HTTP 方式 | 说明 |
|------|-----------|------|
| GetPayConfig | - | 获取支付配置 |
| UnifiedOrder | 普通 | 统一下单 |
| BuildJSAPIConfig | - | 构建 JSAPI 调起支付参数 |
| QueryOrder | 普通 | 订单查询 |
| CloseOrder | 普通 | 关闭订单 |
| HandleNotify | - | 支付回调处理 |
| Refund | mTLS | 申请退款 |
| QueryRefund | 普通 | 退款查询 |
| Transfer | mTLS | 企业付款到零钱 |
| QueryTransfer | mTLS | 企业付款查询 |
| ProfitSharing | mTLS | 请求单次分账 |
| QueryProfitSharing | 普通 | 查询分账结果 |
| AddProfitSharingReceiver | 普通 | 添加分账接收方 |
| RemoveProfitSharingReceiver | 普通 | 删除分账接收方 |
| ProfitSharingReturn | mTLS | 分账回退 |

### 14.5 分账数据格式

分账 API 使用 JSON-in-XML 模式：`receivers`/`receiver` 字段在 XML 中为字符串，实际为 JSON 编码：

```xml
<receivers><![CDATA[{"receiver_list":[
  {"type":"MERCHANT_ID","account":"xxx","amount":100,"description":"分账描述"}
]}]]></receivers>
```

### 14.6 支付回调

```go
// HandleNotify 验证签名 → 更新订单状态（SUCCESS）→ 返回 SUCCESS XML
func (s *PayService) HandleNotify(xmlData []byte) (*PayNotifyResult, error)
```
