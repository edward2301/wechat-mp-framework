# WeChat MP Framework

基于 Beego v2 的微信公众号全功能管理框架，覆盖消息处理、用户管理、菜单管理、模板消息、群发消息、素材管理、二维码、网页授权、微信支付、客服管理、卡券、AI 接口等 **30+ 功能模块**，集成消息队列（RabbitMQ）、对象存储（MinIO）、定时任务、WebSocket 实时通信等基础设施。

## 技术栈

| 类别 | 技术 | 版本 |
|------|------|------|
| 框架 | Beego v2 | 2.3.1 |
| 语言 | Go | 1.25+ |
| 数据库 | PostgreSQL | 14+ |
| 缓存 | Redis | 6.0+ |
| 消息队列 | RabbitMQ | 3.12+ |
| 存储 | MinIO | 最新 |
| 认证 | JWT (HS256) + SSO | - |
| 定时任务 | robfig/cron/v3 | 3.0.1 |
| WebSocket | gorilla/websocket | 1.5.3 |

> 详细技术架构请参考 [ARCHITECTURE.md](ARCHITECTURE.md)

---

## 功能模块总览

### 微信核心能力

| 分类 | 模块 | 说明 |
|------|------|------|
| 消息处理 | 消息接收/回复 | 文本/图片/语音/视频/位置/链接，支持明文/兼容/安全模式 |
| 用户管理 | 用户/标签/黑名单 | 用户信息同步、标签管理、备注修改、黑名单操作 |
| 菜单管理 | 自定义菜单 | 多级菜单 CRUD、发布、个性化菜单（标签匹配） |
| 模板消息 | 模板消息发送 | 模板管理、多种消息类型发送（通知/订单/支付/物流） |
| 订阅通知 | 订阅消息 | 订阅通知模板管理、发送 |
| 素材管理 | 素材管理 | 图片/语音/视频/图文素材上传、下载、同步 |
| 群发消息 | 群发管理 | 按标签/OpenID 群发、预览、删除、速度控制 |
| 二维码 | 二维码 | 临时/永久二维码创建、统计、扫码日志 |
| 网页授权 | OAuth 2.0 | 静默/用户授权、PC 登录、Token 管理 |
| 客服管理 | 客服 | 客服账号管理、在线状态、会话分配 |
| 自动回复 | 关键词回复 | 全匹配/模糊匹配、启用/禁用、回复类型配置 |

### 高级功能

| 分类 | 模块 | 说明 |
|------|------|------|
| 微信支付 | 支付 | 统一下单/查询/关闭、退款、企业付款、分账 |
| 卡券 | 卡券管理 | 创建/查询/删除/核销卡券 |
| JS-SDK | JS-SDK | 签名配置生成（分享/图像/音频/地理位置等） |
| 数据统计 | 统计分析 | 用户/消息/接口统计、高级统计、图表、导出 |
| 对话服务 | 会话管理 | 会话/消息/异常 CRUD、客服分配、消息搜索/导出 |
| OCR 识别 | OCR | 身份证/银行卡/营业执照/行驶证/驾驶证/车牌识别 |
| AI 接口 | AI 开放平台 | 翻译、语音识别 |
| 图像处理 | 图像 | 智能裁剪、二维码/条形码识别 |
| 发票管理 | 电子发票 | 发票创建/查询/PDF 下载、发票卡片管理 |
| 非税票据 | 非税票据 | 票据创建、查询、缴费通知 |
| 一物一码 | 一物一码 | 二维码创建、规则配置、统计查询 |
| 门店小程序 | 门店管理 | 门店创建/查询/审核、类目管理 |
| 草稿/发布 | 草稿/发布 | 草稿创建/查询、发布任务管理 |
| 短链 | 短链 | 长链转短链 |
| 商品卡片 | 商品卡片 | 商品卡片创建 |
| 二维码跳转 | 扫一扫跳转 | 扫码跳转小程序管理 |
| 就医助手 | 就医 | 医院科室/医生查询、挂号 |

### 系统能力

| 分类 | 模块 | 说明 |
|------|------|------|
| 认证 | JWT + SSO | 注册/登录/登出、单点登录互踢、设备绑定 |
| 权限 | RBAC | 角色/权限/路由权限三级缓存管理 |
| 存储 | 对象存储 | MinIO 上传/下载/预签名/健康检查 |
| 定时任务 | Cron | 分布式锁、暂停/恢复/手动触发/动态调度 |
| 监控 | 系统监控 | 服务状态、指标采集、运行时间、健康报警 |
| 实时通信 | WebSocket | 运营控制台推送、在线状态更新 |
| 配置管理 | 公众号类型 | 服务号/订阅号功能权限自动控制 |

---

## 快速开始

### 环境要求

- Go 1.25+
- PostgreSQL 14+
- Redis 6.0+
- MinIO

### 1. 配置

修改 `conf/app.conf`：

```ini
# 微信配置（必填）
wechat_appid = your-app-id
wechat_secret = your-app-secret
wechat_token = your-token
wechat_encodingaeskey = your-aes-key    # 空=明文模式
wechat_account_type = service           # service=服务号, subscription=订阅号

# Redis 缓存配置（Cache 专用，DB:0）
redis_host = 127.0.0.1
redis_port = 6379
redis_password =
redis_db = 0
redis_maxidle = 10
redis_maxactive = 50

# RabbitMQ 消息队列配置
rabbitmq_host = 127.0.0.1
rabbitmq_port = 5672
rabbitmq_user = guest
rabbitmq_password = guest
rabbitmq_vhost = /
rabbitmq_exchange = wechat.mp
rabbitmq_pool_max_channels = 20
rabbitmq_pool_max_idle = 5
rabbitmq_pool_idle_timeout = 300

# PostgreSQL 配置
postgres_host = 127.0.0.1
postgres_port = 5432
postgres_user = postgres
postgres_password = postgres
postgres_dbname = wechat_db

# MinIO 配置
minio_endpoint = 127.0.0.1:9000
minio_access_key = minioadmin
minio_secret_key = minioadmin
minio_bucket_media = wechat-media

# 定时任务
cron_enabled = true
```

> 优先级：环境变量 > .env > app.conf

### 2. 初始化数据库

```bash
psql -U postgres -d wechat_db -f sql/init_database.sql
```

> 数据库也可通过 ORM 自动建表。

### 3. 运行

```bash
# 开发模式（热重载）
bee run

# 生产模式
go build -o wechat-mp-framework .
./wechat-mp-framework
```

### 4. 微信公众号接入

1. 登录 [微信公众平台](https://mp.weixin.qq.com)
2. 进入「设置与开发」→「基本配置」
3. 配置服务器地址：`http://your-domain.com/wechat`
4. 配置 Token（与 `wechat_token` 一致）
5. 选择消息加解密方式（明文/兼容/安全）
6. 提交验证

---

## 配置参考

### 应用配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `appname` | `wechat-beego-framework` | 应用名 |
| `httpport` | `8080` | HTTP 端口 |
| `runmode` | `dev` | 运行模式 (dev/prod) |
| `copyrequestbody` | `true` | 复制请求体 |
| `EnableDocs` | `true` | 启用 API 文档 |

### 日志配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `log_enabled` | `true` | 文件日志持久化 |
| `log_path` | `./logs` | 日志路径 |
| `log_filename` | `app` | 日志文件名 |
| `log_level` | `debug` | 级别: debug/info/warn/error |
| `log_maxsize` | `100` | 单文件最大 MB |
| `log_maxbackups` | `30` | 保留文件数 |
| `log_maxage` | `7` | 保留天数 |
| `log_console` | `true` | 控制台输出 |
| `log_json` | `false` | JSON 格式 |
| `log_separate_error` | `true` | 成功/错误日志分离 |
| `log_daily_rotation` | `true` | 按日分割日志 |

### 微信配置

| 配置项 | 必填 | 说明 |
|--------|------|------|
| `wechat_appid` | 是 | 微信 AppID |
| `wechat_secret` | 是 | 微信 AppSecret |
| `wechat_token` | 是 | 消息校验 Token |
| `wechat_encodingaeskey` | 否 | 安全模式 AES Key（空=明文模式） |
| `wechat_account_type` | 否 | 账号类型：`service`（默认）/ `subscription` |

### Redis Cache 配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `redis_host` | `127.0.0.1` | 主机 |
| `redis_port` | `6379` | 端口 |
| `redis_password` | - | 密码 |
| `redis_db` | `0` | 数据库编号 |
| `redis_maxidle` | `10` | 最大空闲连接 |
| `redis_maxactive` | `50` | 最大活跃连接 |
| `redis_idletimeout` | `240` | 空闲超时(秒) |
| `redis_alert_conn_usage` | `80` | 连接告警阈值(%) |

### RabbitMQ 配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `rabbitmq_host` | `127.0.0.1` | 主机 |
| `rabbitmq_port` | `5672` | 端口 |
| `rabbitmq_user` | `guest` | 用户名 |
| `rabbitmq_password` | `guest` | 密码 |
| `rabbitmq_vhost` | `/` | 虚拟主机 |
| `rabbitmq_exchange` | `wechat.mp` | Exchange 名称（topic 类型） |
| `rabbitmq_pool_max_channels` | `20` | 发布 Channel 池最大 Channel 数 |
| `rabbitmq_pool_max_idle` | `5` | 池中最大空闲 Channel 数 |
| `rabbitmq_pool_idle_timeout` | `300` | 空闲超时(秒) |
| `rabbitmq_alert_conn_usage` | `80` | 连接告警阈值(%) |
| `rabbitmq_consumer_prefetch` | `10` | 消费者并发处理消息数 |
| `rabbitmq_consumer_reconnect_delay` | `1000` | 重连基础延迟(毫秒) |
| `rabbitmq_consumer_reconnect_max_delay` | `30000` | 重连最大延迟(毫秒) |

### PostgreSQL 配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `postgres_host` | `127.0.0.1` | 主机 |
| `postgres_port` | `5432` | 端口 |
| `postgres_user` | `postgres` | 用户名 |
| `postgres_password` | `postgres` | 密码 |
| `postgres_dbname` | `wechat_db` | 数据库名 |
| `postgres_sslmode` | `disable` | SSL 模式 |
| `postgres_maxidleconns` | `10` | 最大空闲连接 |
| `postgres_maxopenconns` | `50` | 最大打开连接 |

### MinIO 配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `minio_endpoint` | `127.0.0.1:9000` | 端点 |
| `minio_access_key` | `minioadmin` | Access Key |
| `minio_secret_key` | `minioadmin` | Secret Key |
| `minio_bucket_media` | `wechat-media` | 媒体 Bucket |
| `minio_use_ssl` | `false` | 使用 SSL |

### Cron 配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `cron_enabled` | `true` | 是否启用定时任务 |

### 健康检查配置

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `health_alert_ttl_hours` | `72` | 健康报警记录 Redis 过期时间(小时) |
| `health_poll_interval_sec` | `10` | 健康状态轮询间隔(秒) |

---

## API 索引

### 认证接口

| 方法 | 路径 | 功能 | 认证 |
|------|------|------|------|
| POST | `/auth/register` | 用户注册 | - |
| POST | `/auth/login` | 用户登录 | - |
| POST | `/auth/logout` | 用户登出 | 需要 |
| GET | `/auth/profile` | 获取资料 | 需要 |
| PUT | `/auth/profile` | 更新资料 | 需要 |
| PUT | `/auth/password` | 修改密码 | 需要 |
| GET | `/auth/sessions` | 获取会话列表 | 需要 |

### 微信消息接口

| 方法 | 路径 | 功能 | 认证 |
|------|------|------|------|
| GET | `/wechat` | URL 验证（微信回调） | - |
| POST | `/wechat` | 接收消息/事件 | - |
| GET | `/wechat/config` | 获取微信配置 | - |
| GET | `/wechat/health` | 微信服务健康检查 | - |

### 基础设置

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/settings` | 获取基础设置 |
| PUT | `/wechat/settings` | 更新基础设置 |
| GET | `/wechat/settings/apikey` | 获取 API 密钥 |
| POST | `/wechat/settings/apikey` | 重置 API 密钥 |
| GET | `/wechat/settings/callback-ip` | 获取回调 IP |
| POST | `/wechat/settings/callback-ip` | 设置回调 IP |
| GET | `/wechat/settings/whitelist` | 获取 IP 白名单 |
| POST | `/wechat/settings/whitelist` | 设置 IP 白名单 |
| GET | `/wechat/settings/certificates` | 获取证书信息 |

### 菜单管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/menu/tree` | 获取菜单树 |
| GET | `/wechat/menu` | 获取菜单列表 |
| POST | `/wechat/menu` | 创建菜单 |
| GET | `/wechat/menu/:id` | 获取菜单详情 |
| PUT | `/wechat/menu/:id` | 更新菜单 |
| DELETE | `/wechat/menu/:id` | 删除菜单 |
| PUT | `/wechat/menu/:id/type` | 修改菜单类型 |
| POST | `/wechat/menu/:id/publish` | 发布单个菜单 |
| POST | `/wechat/menu/publish` | 发布全部菜单 |
| POST | `/wechat/menu/batch` | 批量创建菜单 |
| GET | `/wechat/menu/wechat` | 获取微信端菜单 |
| GET | `/wechat/menu/types` | 获取菜单类型列表 |
| DELETE | `/wechat/menu/all` | 删除所有菜单 |

### 用户管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/users` | 获取用户列表（微信端） |
| GET | `/wechat/users/local` | 获取本地用户列表 |
| GET | `/wechat/users/local/:openid` | 获取本地用户详情 |
| GET | `/wechat/users/:openid` | 获取用户信息（微信端） |
| POST | `/wechat/users/:openid/sync` | 同步用户信息 |
| PUT | `/wechat/users/:openid/remark` | 更新用户备注 |
| GET | `/wechat/users/:openid/tags` | 获取用户标签 |
| POST | `/wechat/users/batch` | 批量获取用户信息 |
| POST | `/wechat/users/sync` | 同步全部用户 |
| GET | `/wechat/users/blacklist` | 获取黑名单 |
| POST | `/wechat/users/blacklist/batch` | 批量拉黑 |
| DELETE | `/wechat/users/blacklist/batch` | 批量取消拉黑 |

### 标签管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/tags` | 获取标签列表（微信端） |
| POST | `/wechat/tags` | 创建标签 |
| GET | `/wechat/tags/local` | 获取本地标签列表 |
| POST | `/wechat/tags/sync` | 同步标签 |
| POST | `/wechat/tags/reconcile` | 标签对账 |
| PUT | `/wechat/tags/:id` | 更新标签 |
| DELETE | `/wechat/tags/:id` | 删除标签 |
| GET | `/wechat/tags/:id/users` | 获取标签下用户 |
| GET | `/wechat/tags/:id/users/count` | 获取标签下用户数 |
| POST | `/wechat/tags/batch` | 批量打标签 |
| DELETE | `/wechat/tags/batch` | 批量取消标签 |

### 素材管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/media` | 获取素材列表 |
| POST | `/wechat/media/upload` | 上传素材 |
| POST | `/wechat/media/news` | 上传图文素材 |
| GET | `/wechat/media/:id` | 获取素材详情 |
| DELETE | `/wechat/media/:id/delete` | 删除素材 |
| GET | `/wechat/media/count` | 获取素材数量 |
| GET | `/wechat/media/types` | 获取素材类型 |
| GET | `/wechat/media/sync` | 从微信同步素材 |
| GET | `/wechat/media/preview` | 预览素材 |
| POST | `/wechat/media/batch-delete` | 批量删除素材 |
| GET | `/wechat/media/search` | 搜索素材 |
| GET | `/wechat/media/image-url` | 获取图片 URL |

### 关键词回复

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/keywords` | 获取关键词列表 |
| POST | `/wechat/keywords` | 创建关键词 |
| GET | `/wechat/keywords/search` | 搜索关键词 |
| GET | `/wechat/keywords/:id` | 获取关键词详情 |
| PUT | `/wechat/keywords/:id` | 更新关键词 |
| DELETE | `/wechat/keywords/:id` | 删除关键词 |
| POST | `/wechat/keywords/:id/toggle` | 切换关键词状态 |
| POST | `/wechat/keywords/batch` | 批量创建关键词 |
| POST | `/wechat/keywords/test` | 测试关键词匹配 |
| GET | `/wechat/keywords/types` | 获取关键词类型 |
| POST | `/wechat/keywords/init` | 初始化默认关键词 |

### 自动回复

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/autoreply` | 设置自动回复规则 |
| GET | `/wechat/autoreply` | 获取自动回复规则 |

### 二维码管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/qrcode/temp` | 创建临时二维码 |
| POST | `/wechat/qrcode/perm` | 创建永久二维码（数字场景） |
| POST | `/wechat/qrcode/perm/str` | 创建永久二维码（字符串场景） |
| GET | `/wechat/qrcode` | 获取二维码列表 |
| GET | `/wechat/qrcode/:id` | 获取二维码详情 |
| DELETE | `/wechat/qrcode/:id` | 删除二维码 |
| POST | `/wechat/qrcode/:id/use` | 标记二维码已使用 |
| GET | `/wechat/qrcode/ticket/:ticket` | 通过 Ticket 获取二维码 |
| DELETE | `/wechat/qrcode/cleanup` | 清理过期二维码 |
| GET | `/wechat/qrcode/stats` | 二维码统计 |

### 短链

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/shortlink/create` | 创建短链 |
| GET | `/wechat/shortlink/query` | 查询短链 |

### 网页授权

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/oauth/url` | 生成授权 URL |
| GET | `/wechat/oauth/token` | 获取 Access Token |
| GET | `/wechat/oauth/refresh` | 刷新 Token |
| GET | `/wechat/oauth/userinfo` | 获取用户信息 |
| GET | `/wechat/oauth/check` | 检查 Token 有效性 |
| POST | `/wechat/oauth/flow` | 完整授权流程 |
| GET | `/wechat/oauth/state/:state` | 获取授权状态 |
| GET | `/wechat/oauth/states` | 获取授权状态列表 |
| DELETE | `/wechat/oauth/cleanup` | 清理过期状态 |
| GET | `/wechat/oauth/pc/url` | 生成 PC 登录 URL |

### 地理位置

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/location/:openid` | 获取最新位置（Redis） |
| GET | `/wechat/location/history?openid=&page=1&page_size=20` | 获取位置历史（PostgreSQL 分页查询） |
| GET | `/wechat/location/nearby?lat=&lng=&radius=1000` | 附近用户搜索（PostgreSQL） |
| GET | `/wechat/location/stats` | 位置统计（Redis SCAN） |
| DELETE | `/wechat/location/cleanup?days=30` | 清理过期位置记录 |

### 模板消息

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/templates` | 获取模板列表（微信端） |
| GET | `/wechat/templates/local` | 获取本地模板列表 |
| GET | `/wechat/templates/available` | 获取可用模板 |
| POST | `/wechat/templates` | 添加模板 |
| POST | `/wechat/templates/sync` | 同步模板 |
| DELETE | `/wechat/templates/:id` | 删除模板 |
| GET | `/wechat/templates/:id/fields` | 获取模板字段 |
| POST | `/wechat/template/send` | 发送模板消息 |
| POST | `/wechat/template/send/notice` | 发送通知模板 |
| POST | `/wechat/template/send/order` | 发送订单模板 |
| POST | `/wechat/template/send/payment` | 发送支付模板 |
| POST | `/wechat/template/send/shipping` | 发送物流模板 |
| GET | `/wechat/template/messages` | 获取模板消息记录 |

### 订阅通知

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/subscribe/templates` | 获取订阅模板列表 |
| POST | `/wechat/subscribe/add_template` | 添加订阅模板 |
| DELETE | `/wechat/subscribe/del_template` | 删除订阅模板 |
| GET | `/wechat/subscribe/category` | 获取类目列表 |
| GET | `/wechat/subscribe/pub_templates` | 获取公共模板 |
| GET | `/wechat/subscribe/keywords` | 获取关键词列表 |
| POST | `/wechat/subscribe/send` | 发送订阅通知 |

### 客服管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/customservice/list` | 获取客服列表 |
| POST | `/wechat/customservice/add` | 添加客服 |
| PUT | `/wechat/customservice/update` | 更新客服 |
| DELETE | `/wechat/customservice/delete` | 删除客服 |
| POST | `/wechat/customservice/invite` | 邀请绑定客服 |
| GET | `/wechat/customservice/online` | 获取在线客服列表 |
| POST | `/wechat/customservice/avatar` | 上传客服头像 |
| GET | `/wechat/customservice/records` | 获取客服聊天记录 |
| POST | `/wechat/customservice/typing` | 发送正在输入状态 |

### 草稿管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/draft/add` | 创建草稿 |
| GET | `/wechat/draft/list` | 获取草稿列表 |
| GET | `/wechat/draft/:media_id` | 获取草稿详情 |
| DELETE | `/wechat/draft/delete` | 删除草稿 |

### 发布能力

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/publish/submit` | 发布草稿 |
| GET | `/wechat/publish/:publish_id` | 获取发布状态 |
| GET | `/wechat/publish/batch` | 批量获取发布结果 |
| DELETE | `/wechat/publish/delete` | 删除发布 |

### 商品卡片

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/productcard/create` | 创建商品卡片 |

### 留言管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/comment/list` | 获取留言列表 |
| POST | `/wechat/comment/markelect` | 精选留言 |
| POST | `/wechat/comment/unmarkelect` | 取消精选留言 |
| POST | `/wechat/comment/delete` | 删除留言 |
| POST | `/wechat/comment/reply` | 回复留言 |
| POST | `/wechat/comment/reply/delete` | 删除回复 |
| POST | `/wechat/comment/open` | 开启留言 |
| POST | `/wechat/comment/close` | 关闭留言 |

### 群发消息

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/mass/sendall` | 按标签群发 |
| POST | `/wechat/mass/send` | 按 OpenID 群发 |
| POST | `/wechat/mass/preview` | 预览群发 |
| GET | `/wechat/mass/:msg_id/status` | 获取群发状态 |
| POST | `/wechat/mass/delete` | 删除群发 |
| GET | `/wechat/mass/speed` | 获取群发速度 |
| POST | `/wechat/mass/speed` | 设置群发速度 |

### JS-SDK

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/jssdk/config` | 获取 JS-SDK 配置 |

### AI 接口

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/ai/translate` | 翻译 |
| POST | `/wechat/ai/voice/recognize` | 语音识别 |

### OCR 识别

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/ocr/idcard` | 身份证识别 |
| POST | `/wechat/ocr/bankcard` | 银行卡识别 |
| POST | `/wechat/ocr/bizlicense` | 营业执照识别 |
| POST | `/wechat/ocr/driving` | 驾驶证识别 |
| POST | `/wechat/ocr/drivinglicense` | 行驶证识别 |
| POST | `/wechat/ocr/printedtext` | 印刷文字识别 |
| POST | `/wechat/ocr/vehicle` | 车牌识别 |

### 图像处理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/image/crop` | 智能裁剪 |
| POST | `/wechat/image/scancode` | 二维码/条形码识别 |

### 门店小程序

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/store/create` | 创建门店 |
| GET | `/wechat/store/:poi_id` | 获取门店详情 |
| GET | `/wechat/store/list` | 获取门店列表 |
| PUT | `/wechat/store/update` | 更新门店 |
| DELETE | `/wechat/store/delete` | 删除门店 |
| GET | `/wechat/store/category` | 获取类目 |

### 发票管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/invoice/create` | 创建发票 |
| POST | `/wechat/invoice/query` | 查询发票 |
| GET | `/wechat/invoice/pdf` | 获取发票 PDF |
| POST | `/wechat/invoice/card/create` | 创建发票卡片 |
| POST | `/wechat/invoice/card/query` | 查询发票卡片 |
| POST | `/wechat/invoice/card/insert` | 插入发票卡片 |
| POST | `/wechat/invoice/card/update_status` | 更新发票状态 |
| POST | `/wechat/invoice/card/clear` | 清除发票卡片 |
| GET | `/wechat/invoice/card/titles` | 获取发票抬头 |

### 非税票据

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/nontax/create` | 创建非税票据 |
| POST | `/wechat/nontax/query` | 查询非税票据 |
| POST | `/wechat/nontax/bill` | 获取票据信息 |
| POST | `/wechat/nontax/pay_notify` | 缴费通知 |

### 一物一码

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/marketcode/create` | 创建二维码 |
| POST | `/wechat/marketcode/query` | 查询二维码 |
| POST | `/wechat/marketcode/rule/create` | 创建规则 |
| POST | `/wechat/marketcode/rule/query` | 查询规则 |
| POST | `/wechat/marketcode/stat` | 统计查询 |

### 就医助手

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/medical/search` | 搜索医院/科室/医生 |

### 二维码跳转小程序

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/qrcodejump/create` | 创建跳转规则 |
| GET | `/wechat/qrcodejump/get` | 获取跳转规则 |
| GET | `/wechat/qrcodejump/list` | 获取跳转规则列表 |
| POST | `/wechat/qrcodejump/publish` | 发布跳转规则 |
| POST | `/wechat/qrcodejump/delete` | 删除跳转规则 |
| POST | `/wechat/qrcodejump/download` | 下载二维码 |

### 服务器 IP 管理

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/server/ip` | 获取微信回调 IP |
| GET | `/wechat/server/ip/local` | 获取本地回调 IP |
| GET | `/wechat/server/ip/local/api` | 获取本地 API IP |
| GET | `/wechat/server/ip/local/all` | 获取全部本地 IP |
| POST | `/wechat/server/ip/refresh` | 刷新 IP 列表 |
| DELETE | `/wechat/server/ip/cleanup` | 清理旧 IP |

### 对话服务

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/conversation/sessions` | 创建会话 |
| GET | `/wechat/conversation/sessions/active` | 获取活跃会话 |
| GET | `/wechat/conversation/sessions/stats` | 会话统计 |
| GET | `/wechat/conversation/sessions/overview` | 会话概览 |
| GET | `/wechat/conversation/session/:id` | 获取会话详情 |
| PUT | `/wechat/conversation/session/:id` | 更新会话 |
| DELETE | `/wechat/conversation/session/:id` | 关闭会话 |
| GET | `/wechat/conversation/session/:id/summary` | 会话摘要 |
| POST | `/wechat/conversation/session/:id/assign` | 分配客服 |
| POST | `/wechat/conversation/session/:id/read` | 标记已读 |
| GET | `/wechat/conversation/session/openid/:openid` | 按 OpenID 查找会话 |
| POST | `/wechat/conversation/message` | 发送消息 |
| GET | `/wechat/conversation/session/:id/messages` | 获取消息列表 |
| GET | `/wechat/conversation/session/:id/unread` | 获取未读消息 |
| GET | `/wechat/conversation/session/:id/search` | 搜索消息 |
| GET | `/wechat/conversation/session/:id/export` | 导出消息 |
| POST | `/wechat/conversation/message/:msg_id/read` | 标记消息已读 |
| POST | `/wechat/conversation/exception` | 记录异常 |
| GET | `/wechat/conversation/exceptions` | 获取异常列表 |
| GET | `/wechat/conversation/exception/:id` | 获取异常详情 |
| PUT | `/wechat/conversation/exception/:id` | 处理异常 |
| GET | `/wechat/conversation/exception/stats` | 异常统计 |

### 卡券管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/card/create` | 创建卡券 |
| GET | `/wechat/card/:card_id` | 查询卡券 |
| POST | `/wechat/card/:card_id/delete` | 删除卡券 |
| POST | `/wechat/card/:card_id/consume` | 核销卡券 |

### 数据统计

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/wechat/statistics/users/summary` | 用户摘要统计 |
| GET | `/wechat/statistics/users/daily` | 用户日统计 |
| GET | `/wechat/statistics/articles/summary` | 图文摘要统计 |
| GET | `/wechat/statistics/articles/daily` | 图文日统计 |
| GET | `/wechat/statistics/messages/daily` | 消息日统计 |
| GET | `/wechat/statistics/interfaces/daily` | 接口日统计 |
| GET | `/wechat/statistics/advanced/users` | 高级用户统计 |
| GET | `/wechat/statistics/advanced/articles` | 高级图文统计 |
| GET | `/wechat/statistics/advanced/messages` | 高级消息统计 |
| GET | `/wechat/statistics/advanced/interfaces` | 高级接口统计 |
| GET | `/wechat/statistics/chart/users` | 用户统计图表 |
| GET | `/wechat/statistics/chart/articles` | 图文统计图表 |
| GET | `/wechat/statistics/chart/messages` | 消息统计图表 |
| GET | `/wechat/statistics/chart/interfaces` | 接口统计图表 |
| GET | `/wechat/statistics/realtime` | 实时统计 |
| GET | `/wechat/statistics/report` | 统计报表 |
| POST | `/wechat/statistics/export` | 导出统计数据 |

### 微信支付

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/wechat/pay/unifiedorder` | 统一下单 |
| GET | `/wechat/pay/order/:out_trade_no` | 查询订单 |
| POST | `/wechat/pay/close` | 关闭订单 |
| POST | `/wechat/pay/notify` | 支付回调 |
| POST | `/wechat/pay/refund` | 申请退款 |
| POST | `/wechat/pay/refund/query` | 退款查询 |
| POST | `/wechat/pay/transfer` | 企业付款 |
| POST | `/wechat/pay/transfer/query` | 企业付款查询 |
| POST | `/wechat/pay/profitsharing` | 请求分账 |
| POST | `/wechat/pay/profitsharing/query` | 分账查询 |
| POST | `/wechat/pay/profitsharing/receiver/add` | 添加分账接收方 |
| POST | `/wechat/pay/profitsharing/receiver/remove` | 删除分账接收方 |
| POST | `/wechat/pay/profitsharing/return` | 分账回退 |

### 管理员接口

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/admin/users` | 获取用户列表 |
| POST | `/admin/users` | 创建用户 |
| GET | `/admin/users/stats` | 用户统计 |
| GET | `/admin/users/permissions` | 获取用户权限 |
| GET | `/admin/users/:id` | 获取用户详情 |
| PUT | `/admin/users/:id` | 更新用户 |
| DELETE | `/admin/users/:id` | 删除用户 |
| PUT | `/admin/users/:id/password` | 修改用户密码 |
| PUT | `/admin/users/:id/role` | 分配角色 |
| POST | `/admin/users/check-permission` | 检查权限 |
| GET | `/admin/roles` | 获取角色列表 |
| POST | `/admin/roles` | 创建角色 |
| GET | `/admin/roles/:id` | 获取角色详情 |
| PUT | `/admin/roles/:id` | 更新角色 |
| DELETE | `/admin/roles/:id` | 删除角色 |
| PUT | `/admin/roles/:id/permissions` | 分配角色权限 |
| GET | `/admin/permissions` | 获取权限列表 |
| GET | `/admin/users/:id/roles` | 获取用户角色 |
| PUT | `/admin/users/:id/roles` | 分配用户角色 |

### 存储管理

| 方法 | 路径 | 功能 |
|------|------|------|
| POST | `/storage/media` | 上传文件 |
| GET | `/storage/media/:bucket/:path` | 获取文件 |
| DELETE | `/storage/media/:bucket/:path` | 删除文件 |
| GET | `/storage/presigned/:bucket/:path` | 获取预签名 URL |
| GET | `/storage/list/:bucket` | 列出文件 |
| GET | `/storage/stats` | 存储统计 |
| GET | `/storage/health` | 存储健康检查 |

### 系统监控

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/system/info` | 系统信息 |
| GET | `/system/status` | 服务状态 |
| GET | `/system/cron` | 定时任务列表 |
| POST | `/system/cron/:name` | 手动触发任务 |
| POST | `/system/cron/:name/pause` | 暂停任务 |
| POST | `/system/cron/:name/resume` | 恢复任务 |
| POST | `/system/cron/:name/schedule` | 更新调度表达式 |
| POST | `/system/cron/:name/description` | 更新描述 |
| GET | `/system/metrics` | 系统指标 |
| GET | `/system/uptime` | 运行时间 |
| GET | `/system/health/alerts` | 健康报警 |

### WebSocket 接口

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/ws/console` | 运营控制台实时推送 |
| GET | `/ws/status` | WebSocket 服务状态 |
| POST | `/ws/push/template` | 推送模板消息状态 |

### RESTful API

| 方法 | 路径 | 功能 |
|------|------|------|
| GET | `/api/users` | 获取用户列表 |
| GET | `/api/users/:id` | 获取用户详情 |

---

## 响应格式

### 成功响应

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 分页响应

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### 错误响应

```json
{
  "code": 1001,
  "message": "invalid token",
  "data": null
}
```

### 错误码范围

| 范围 | 说明 |
|------|------|
| 0 | 成功 |
| 400-499 | 客户端错误 |
| 500-599 | 服务端错误 |
| 1000-1999 | 业务错误（Token/用户/权限） |
| 2000-2999 | 微信业务错误 |
| 3000-3999 | 参数校验错误 |
