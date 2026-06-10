# Project Conventions

本文档定义项目开发规范与约束，供开发团队遵循。所有规则均为**强制要求**，如有例外需经团队评审。

---

## 目录

- [一、API 接口规范](#一api-接口规范)
- [二、数据层规范](#二数据层规范)
- [三、代码质量规范](#三代码质量规范)
  - [3.1 代码组织](#31-代码组织)
  - [3.2 前端样式分离](#32-前端样式分离---禁止在-js-中编写-css)
  - [3.3 通用工具类速查](#33-通用工具类速查)
- [四、检查清单](#四检查清单)
  - [4.1 新增 Handler 时](#41-新增-handler-时)
  - [4.2 前端文件检查](#42-前端文件检查)
  - [4.3 提交代码前](#43-提交代码前)
  - [4.4 路由与 API 职责分离检查](#44-路由与-api-职责分离检查)
- [五、路由与 API 职责分离](#五路由与-api-职责分离)
- [六、MinIO 资源文件规范](#六minio-资源文件规范)
- [扩展指南](#扩展指南)

---

## 一、API 接口规范

### 1.1 DTO 命名规范

| 类型 | 命名规则 | 示例 |
|------|----------|------|
| 请求结构体 | `XXXRequest` | `LoginRequest`、`CreateMenuRequest` |
| 响应结构体 | `XXXResponse` | `LoginResponse`、`MenuDetailResponse` |
| 通用结构体 | `XXXDTO` 或描述性名称 | `PagedResult`、`ErrorResponse` |

### 1.2 DTO 定义位置

| 类型 | 位置 | 示例 |
|------|------|------|
| **业务 DTO** | `api/{module}/dto.go` | `api/auth/dto.go`、`api/menu/dto.go` |
| **通用 DTO** | `api/dto/` | `api/dto/common.go`（分页、通用结构） |

> **原则**：不要提前过度设计，只有当多个模块需要共用时才提取到 `api/dto/`

### 1.3 请求体规范

使用 `ParseJSON()` 解析请求体时，必须定义明确的 `XXXRequest` 结构体。

```go
// ✅ 正确：定义明确的 Request
type LoginRequest struct {
    Username string `json:"username" valid:"Required;MinSize(3);MaxSize(50)"`
    Password string `json:"password" valid:"Required;MinSize(6)"`
}

// ❌ 错误：使用匿名结构体
c.ParseJSON(&struct {
    Username string `json:"username"`
    Password string `json:"password"`
}{})
```

### 1.4 响应体规范

对外 API 响应时，必须定义明确的 `XXXResponse` 结构体。

```go
// ✅ 正确：定义明确的 Response
type LoginResponse struct {
    Token     string `json:"token"`
    ExpiresAt int64  `json:"expires_at"`
}

// ❌ 错误：使用匿名结构体
response.Success(c, gin.H{"token": "xxx", "expires_at": 123456})
```

**禁止匿名结构体**：Handler 层禁止使用匿名结构体解析或返回 JSON 数据。

**原因**：
1. **类型安全**：编译时检查字段
2. **可维护性**：便于添加文档注释
3. **可测试性**：便于单元测试
4. **接口契约**：明确数据边界

**Service 层类型直接使用**：Service 层返回的 Model 类型、DTO 类型，在 Handler 层直接使用，不要重新定义。

```go
// ✅ 正确：直接使用 Service 返回的类型
func (h *UserHandler) GetUser(c *gin.Context) {
    user, err := h.userService.GetUser(id)
    response.Success(c, user)  // 直接使用 Service 返回的类型
}

// ❌ 错误：重复定义
type UserResponse struct {
    ID       uint   `json:"id"`
    Username string `json:"username"`
    // ... 重复定义 Service 已有的类型
}
```

### 1.5 参数校验规范

使用 `valid` 标签定义校验规则（基于 Beego validation），`ParseJSON()` 会自动验证。

```go
type CreateMenuRequest struct {
    Name      string `json:"name" valid:"Required;MaxSize(40)"`
    Type      string `json:"type"`
    Key       string `json:"key" valid:"MaxSize(128)"`
    URL       string `json:"url"`
    ParentID  *uint  `json:"parent_id"`
    SortOrder int    `json:"sort_order"`
}
```

**常用 valid 规则**：

| 规则 | 说明 |
|------|------|
| `Required` | 必填字段 |
| `MinSize(n)` | 最小长度 |
| `MaxSize(n)` | 最大长度 |
| `Min(n)` | 最小值 |
| `Max(n)` | 最大值 |
| `Range(min,max)` | 值范围 |
| `Email` | 邮箱格式 |
| `URL` | URL 格式 |
| `IP` | IP 格式 |
| `Mobile` | 手机号格式 |
| `Alpha` | 字母 |
| `Numeric` | 数字 |

**Handler 不再做参数校验**：参数校验全部交由 DTO 的 `valid` 标签完成，`ParseJSON()` 自动触发验证。

```go
// ✅ 正确：参数校验由 DTO valid 标签 + ParseJSON 完成
func (h *Handler) CreateMenu() {
    var req CreateMenuRequest
    if err := h.ParseJSON(&req); err != nil {
        h.Fail(400, err.Error())  // 验证失败自动返回 400
        return
    }
    // 直接使用 req，无需手动校验
}

// ❌ 错误：Handler 中手动校验
func (h *Handler) CreateMenu() {
    var req CreateMenuRequest
    if err := h.ParseJSON(&req); err != nil {
        h.Fail(400, err.Error())
        return
    }
    // 重复校验
    if req.Name == "" {
        h.Fail(400, "name is required")
        return
    }
}
```

---

## 二、数据层规范

### 2.1 数据库表管理

**强制约束**：本项目严禁程序在运行时自动创建、修改或删除数据库表。数据库表结构的管理必须由 DBA 或开发人员手工执行。

#### 禁止的行为

| 行为 | 原因 |
|------|------|
| `orm.RunSyncdb()` | 自动同步表结构，可能丢失数据 |
| `AutoMigrate` | ORM 自动迁移，可能改变字段类型 |
| `CreateTable()` | 程序启动时自动建表 |
| `Exec("ALTER TABLE...")` | 程序运行时修改表结构 |
| `Exec("DROP TABLE...")` | 程序运行时删除表 |

#### 正确的开发流程

1. **开发环境**：手动执行 SQL 脚本修改表结构
2. **测试环境**：通过正式的数据库迁移流程
3. **生产环境**：由 DBA 审核后执行 SQL 变更

#### 代码审查要点

提交代码前，检查是否存在以下模式：

```go
// ❌ 禁止
orm.RunSyncdb(...)
db.Exec("CREATE TABLE ...")
db.Exec("ALTER TABLE ...")
model.CreateTable()

// ✅ 允许
db.QueryTable(...)    // 读取数据
db.Insert(...)        // 插入数据
db.Update(...)        // 更新数据
db.Delete(...)        // 删除数据
```

#### 违反约束的后果

- 程序可能在非预期时间修改表结构
- 可能导致生产环境数据丢失
- 违反数据库变更审计要求
- 难以追踪和回滚

---

## 三、代码质量规范

### 3.1 代码组织

**文件组织示例**：

```
api/
├── dto/                      # 通用 DTO
│   ├── common.go            # 分页、通用响应
│   └── errors.go            # 错误码定义
├── auth/
│   ├── handler.go           # 认证接口
│   └── dto.go               # 认证 DTO（LoginRequest、LoginResponse）
├── menu/
│   ├── handler.go           # 菜单接口
│   └── dto.go               # 菜单 DTO（CreateMenuRequest、MenuDetailResponse）
└── ...
```

### 3.2 前端样式分离 —— 禁止在 JS 中编写 CSS

**规则**：严格禁止在 JavaScript 文件中通过 `style="..."` 属性或 `.style.xxx` 直接插入内联 CSS 样式。所有样式必须定义在 `static/css/` 对应的 CSS 文件中，通过 `class` 属性引用。

**违规示例**：

```javascript
// ❌ 禁止：内联 style 属性
html += '<div style="display:flex;gap:8px;color:var(--text-muted);">';
element.style.display = 'none';
```

**正确方式**：

```javascript
// ✅ 正确：使用 class 引用 CSS
html += '<div class="u-flex-8 u-text-muted">';
element.classList.add('hide-input');
```

**CSS 文件组织**：

| CSS 文件 | 用途 |
|----------|------|
| `_utilities.css` | 通用工具类（间距 `.u-mb-12`、弹性布局 `.u-flex-8`、文字 `.u-text-11` 等） |
| `_table.css` | 表格相关样式（列宽 `.col-num`、空态 `.table-empty`、徽标 `.badge-status` 等） |
| `_buttons.css` | 按钮组件样式 |
| `_module-*.css` | 各业务模块专属样式 |

**命名约定**：

| 前缀 | 含义 | 示例 |
|------|------|------|
| `.u-` | Utility 工具类 | `.u-mb-12`, `.u-flex-8`, `.u-text-muted` |
| `.col-` | 表格列 | `.col-num`, `.col-actions`, `.col-openid` |
| `.badge-` | 状态徽标 | `.badge-status`, `.badge-danger`, `.badge-success` |
| `.section-` | 区域标题 | `.section-heading`, `.section-title-compact` |
| `.table-` | 表格通用 | `.table-empty`, `.table-status-msg` |
| `.tag-` | 标签相关 | `.tag-filter-chip`, `.tag-manage-row` |

### 3.3 通用工具类速查

**间距**：

| 类名 | 效果 |
|------|------|
| `.u-mb-8` ~ `.u-mb-20` | `margin-bottom` |
| `.u-mt-4` ~ `.u-mt-24` | `margin-top` |
| `.u-p-12` ~ `.u-p-20` | `padding` |

**弹性布局**：

| 类名 | 效果 |
|------|------|
| `.u-flex` | `display: flex` |
| `.u-flex-8` / `.u-flex-12` | `display: flex; gap: 8px/12px` |
| `.u-flex-center` | `display: flex; align-items: center; gap: 8px` |
| `.u-flex-1` | `flex: 1` |
| `.u-flex-wrap` | `flex-wrap: wrap` |

**文字**：

| 类名 | 效果 |
|------|------|
| `.u-text-11` ~ `.u-text-15` | `font-size` |
| `.u-text-muted` / `.u-text-danger` / `.u-text-secondary` | `color` |
| `.u-font-500` / `.u-font-600` | `font-weight` |
| `.u-font-mono` | `font-family: monospace` |
| `.u-nowrap` | `white-space: nowrap` |
| `.u-break-all` | `word-break: break-all` |
| `.u-ellipsis` | 单行截断 + 省略号 |

**宽度**：

| 类名 | 效果 |
|------|------|
| `.u-maxw-120` ~ `.u-maxw-320` | `max-width` |
| `.u-w-80` ~ `.u-w-200` | `width` |

---

## 四、检查清单

### 4.1 新增 Handler 时

- [ ] 是否使用了 `ParseJSON` / `ShouldBindJSON`？是 → 需要定义 `XXXRequest`
- [ ] 是否有对外响应？是 → 需要定义 `XXXResponse`
- [ ] 是否使用了匿名结构体？否 → 符合规范
- [ ] DTO 是否包含 `valid` 标签？是 → 符合规范
- [ ] Handler 中是否有手动校验？否 → 符合规范

### 4.2 前端文件检查

- [ ] JS 文件中是否包含 `style="..."` 内联样式？否 → 符合规范（见 3.2）

### 4.3 提交代码前

- [ ] 是否包含数据库自动迁移代码？否 → 符合规范
- [ ] 是否通过 `os.Create` / `ioutil.WriteFile` 直接将文件写入应用本地磁盘？否 → 必须通过 MinIO 统一管理（见 **六**）
- [ ] 前端或其他客户端是否通过 Go 代理 URL 访问资源文件？否 → 必须直接使用 MinIO URL（见 6.2）
- [ ] `go build ./...` 是否通过？是 → 符合规范
- [ ] `go fmt ./...` 是否通过？是 → 符合规范
- [ ] `go vet ./...` 是否通过？是 → 符合规范

### 4.4 路由与 API 职责分离检查

- [ ] 功能是否为微信服务号官方接口封装？是 → 放入 `api/{module}/`，注册到 `wechat.go`
- [ ] 功能是否为后台系统管理（管理员 CRUD、角色权限）？是 → 放入 `api/admin/`，注册到 `system.go`
- [ ] `wechat.go` 是否被修改？（不应修改，前端适配）
- [ ] 前端调用的 API 路径是否与路由注册路径一致？
- [ ] 路由是否在 Handler 实现之前已注册？（先有路由，再有 Handler）

---

## 五、路由与 API 职责分离

### 5.1 核心原则

```
routers/         → 路由注册层（路由是权威，API 配合调整）
    wechat.go    → 微信官方 API 路由 — 不可修改，保持与微信文档 1:1
    system.go    → 系统管理路由 — 后台管理员系统
    router.go    → 中间件、初始化编排

api/             → Handler 层（按业务领域划分，不是按调用方划分）
    user/        → 微信服务号标准接口（标签、用户、黑名单等）
    admin/       → 后台管理员系统（管理员 CRUD、角色权限）
    {module}/    → 其他微信服务号标准接口（menu、mass、template 等）
```

### 5.2 强制约束

#### 规则 1：`routers/wechat.go` 不可修改

- **必须**与微信官方 API 文档保持 1:1 对应关系
- 不可删除、不可重命名路径、不可更改 HTTP 方法
- 如果需要适配前端或其他调用方，**修改调用方**，而不是修改 `wechat.go`
- 扩展功能（非微信 API 端点）可以追加在 `wechat.go` 文件末尾的「框架扩展功能」区域

**原因**：`wechat.go` 是运维同学查阅微信文档的对照文件，也是未来升级微信 API 的基础参考。修改它会破坏可维护性。

#### 规则 2：API 按业务领域划分，不按调用方划分

| 业务性质 | 所属 api 目录 | 路由文件 | 路径前缀 |
|---------|-------------|---------|---------|
| 微信服务号标准接口（如用户管理、标签管理、黑名单、菜单、素材、模板消息、群发等） | `api/{module}/` | `wechat.go` | `/wechat/*` |
| 后台管理员系统（管理员用户 CRUD、角色、权限） | `api/admin/` | `system.go` | `/admin/*` |
| 认证模块（登录、登出、修改密码） | `api/auth/` | `system.go` | `/auth/*` |
| 系统监控、存储管理等 | 对应 `api/{module}/` | `system.go` | `/system/*`、`/storage/*` |

**关键判定**：功能是否是对微信服务号官方接口的封装？
- **是** → 放入对应的 `api/{module}/`，即使后台管理页面也需要调用它
- **否**（纯系统内部功能，无微信 API 对应关系）→ 放入 `api/admin/` 或其他系统模块

**反例**（❌ 错误）：
- 在 `api/admin/` 中实现微信标签管理 → 标签管理是微信标准接口，应属于 `api/user/`
- 在 `api/admin/` 中实现微信黑名单管理 → 黑名单是微信标准接口，应属于 `api/user/`

**正例**（✅ 正确）：
- `api/user/` 提供微信用户/标签/黑名单接口 → 后台管理页面通过 `/wechat/*` 调用
- `api/admin/` 提供管理员用户 CRUD → 后台管理页面通过 `/admin/*` 调用

#### 规则 3：以路由为准，API 配合调整

- 路由文件（`routers/wechat.go`、`routers/system.go`）是权威依据
- API Handler 的方法签名、接口路径必须与路由注册匹配
- 新增功能时，先在路由文件中注册路由，再到对应 `api/{module}/` 中实现 Handler

**原因**：路由文件定义了系统的对外契约，API 层是实现契约的执行者。

#### 规则 4：前端调用路径适配路由

- 前端调用后端 API 时，使用路由文件中注册的实际路径
- 当路由路径变更时，由前端 JS 修改调用 URL，而不是修改路由文件
- 后台管理页面调用微信标准接口时，直接使用 `/wechat/*` 路径，不经过 `/admin/*` 中转

**反例**（❌ 错误）：
- 前端调用 `/admin/wechat/tags` → 再转到 `api/user` → 增加无意义的路由层

**正例**（✅ 正确）：
- 前端直接调用 `/wechat/tags` → 直接到达 `api/user`

### 5.3 目录结构示意

```
api/
├── user/                    # 微信服务号 — 用户管理
│   ├── handler.go           # 标签/用户/黑名单等 Handler
│   └── dto.go               # 对应 DTO
├── admin/                   # 后台管理 — 管理员系统
│   ├── handler.go           # 管理员用户 CRUD
│   ├── permission_handler.go # 角色权限管理
│   └── dto.go               # 对应 DTO
├── menu/                    # 微信服务号 — 菜单管理
├── mass/                    # 微信服务号 — 群发消息
├── template/                # 微信服务号 — 模板消息
└── ...
```

### 5.4 检查清单

- [ ] 功能是否为微信服务号官方接口封装？是 → 放入 `api/{module}/`，注册到 `wechat.go`
- [ ] 功能是否为后台系统管理？是 → 放入 `api/admin/`，注册到 `system.go`
- [ ] `wechat.go` 是否被修改？（不应修改，前端适配）
- [ ] 前端调用的 API 路径是否与路由注册路径一致？
- [ ] 路由文件是否在 `api/{module}/` 之前定义？（先有路由，再有 Handler）

---

## 六、MinIO 资源文件规范

### 6.1 核心原则：通过 MinIO 统一管理资源文件

所有用户上传、系统生成、业务处理过程中产生的**资源文件**（图片、音视频、文档、导出文件、素材缓存等），必须通过 MinIO 对象存储服务进行统一管理，**禁止绕过 MinIO 直接使用 `os.Create` / `ioutil.WriteFile` 等将文件写入应用服务器本地磁盘**。

```go
// ✅ 正确：通过 MinIO 服务存储
data, _ := io.ReadAll(file)
url, err := storage.GetStorageService().UploadBytes(
    storage.BucketMedia,             // bucket
    "avatar/2026/06/01/u_001.jpg",   // 规范路径
    data,
    "image/jpeg",
)

// ❌ 错误：直接写入应用服务器本地磁盘（无管理、无监控、无法扩容）
f, _ := os.Create("./uploads/avatar.jpg")
f.Write(data)
```

**原因**：MinIO 虽然是本地部署，但它提供了对象存储的标准管理能力——统一路径规约、访问策略控制、预签名 URL、健康监控、高可用扩展。直接用 `os.Create` 写入磁盘等于绕过所有基础设施，文件散落在各节点，无法统一管理。

### 6.2 文件访问必须通过 MinIO

资源文件的 URL 必须来源于 MinIO，**禁止通过 Go 应用代理文件流**。即不得使用 `/storage/media/:bucket/:path` 等代理接口对外提供文件访问。

```go
// ✅ 正确：直接返回 MinIO 公开 URL
url, _ := storage.GetStorageService().GetFileURL("wechat-media", "image/abc.jpg")
// 前端直接访问 http://minio-host:9000/wechat-media/image/abc.jpg

// ✅ 正确：返回 MinIO 预签名 URL（私有 Bucket 场景）
url, _ := storage.GetStorageService().GetPresignedURL("wechat-private", "report.pdf", 24*time.Hour)

// ❌ 错误：通过 Go 应用读取 MinIO 再转发
data, _ := storage.GetStorageService().DownloadFile("wechat-media", "image/abc.jpg")
c.Ctx.WriteString(string(data)) // 禁止！增加服务端负担，失去 CDN 加速能力
```

#### 例外情况

仅允许在以下内部处理场景中使用代理模式（`/storage/media/:bucket/:path`）：
- **后端内部下载**：如导出压缩包、图片处理（裁剪/水印）、AI 识别等需要在服务端处理文件内容后再响应的场景
- **权限校验**：需要校验用户身份后才允许访问的私有文件
- 此类场景应使用预签名 URL 代替代理转发，仅在无法使用预签名时回退到代理

### 6.3 文件路径命名规范

MinIO 对象路径采用 `{分类}/{日期}/{文件名}` 三层结构：

| 类别 | 路径前缀 | 说明 |
|------|---------|------|
| 头像 | `avatar/` | 用户头像 |
| 微信素材 | `wechat-media/` | 从微信下载的媒体素材 |
| 文件导出 | `export/` | 系统生成的导出文件（CSV/Excel） |
| 临时文件 | `temp/` | 临时处理文件，需定期清理 |
| 日志归档 | `logs/` | 历史日志归档 |
| AI 生成 | `ai-gen/` | AI 生成的图片/内容 |

路径格式示例：
```
avatar/2026/06/01/u_001.jpg
wechat-media/2026/06/01/media_abc123.jpg
export/2026/06/01/users_20260601.csv
temp/session_abc/input.png
```

### 6.4 Bucket 使用规范

| Bucket 名称 | 访问策略 | 用途 |
|-------------|---------|------|
| `wechat-media` | 公开读取 | 默认媒体存储，前端直接引用 |
| `wechat-private` | 私有 | 包含敏感信息的文件，需预签名访问 |
| 其他业务 Bucket | 按需设置 | 新增 Bucket 需在 `services/storage/storage_service.go` 的 `defaultBuckets` 中注册 |

### 6.5 预签名 URL 有效期

| 场景 | 建议有效期 |
|------|-----------|
| 临时预览 | 1 小时 |
| 文件下载 | 24 小时 |
| 导出文件链接 | 7 天 |
| 永久分享 | 使用公开 Bucket + 公开 URL |

---

## 扩展指南

### 添加新规范模块

如需添加新的规范模块，请在对应位置插入，并遵循以下格式：

```markdown
## N、规范类别名称

### N.1 子规范项

内容描述...

### N.2 子规范项

内容描述...
```

### 更新检查清单

如有新的检查项，请在「四、检查清单」章节添加。
