-- ============================================================
-- WeChat MP Framework - PostgreSQL 数据库初始化脚本
-- 目标数据库: PostgreSQL 10+
-- 说明: 本脚本具备幂等性，可重复执行不会报错
--       支持清空数据库后一键完成所有初始化
-- ============================================================

-- ============================================================
-- 第0步: 事务开始
-- 说明: 所有操作在同一事务中执行，任一步骤失败则全部回滚
-- ============================================================

BEGIN;

-- ============================================================
-- 删除旧表（幂等，重复执行安全）
-- ============================================================
DROP TABLE IF EXISTS wechat_user_info CASCADE;
DROP TABLE IF EXISTS wechat_user_tag_relation CASCADE;
DROP TABLE IF EXISTS wechat_user_tag CASCADE;
DROP TABLE IF EXISTS wechat_server_ip CASCADE;
DROP TABLE IF EXISTS wechat_oauth_state CASCADE;
DROP TABLE IF EXISTS wechat_menu CASCADE;
DROP TABLE IF EXISTS wechat_template CASCADE;
DROP TABLE IF EXISTS wechat_material CASCADE;
DROP TABLE IF EXISTS wechat_qrcode_scan_log CASCADE;
DROP SEQUENCE IF EXISTS wechat_temp_qrcode_id_seq CASCADE;
DROP TABLE IF EXISTS wechat_keyword_reply CASCADE;
DROP TABLE IF EXISTS wechat_mass_send_record CASCADE;
DROP TABLE IF EXISTS wechat_pay_order CASCADE;
DROP TABLE IF EXISTS wechat_pay_profit_sharing CASCADE;
DROP TABLE IF EXISTS wechat_pay_transfer CASCADE;
DROP TABLE IF EXISTS wechat_card CASCADE;

-- ============================================================
-- 第1步: 创建公共函数（必须在所有表之前定义）
-- ============================================================

-- 创建更新时间自动更新的触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ============================================================
-- 第2步: 创建系统用户表 (users)
-- 用途: 存储系统用户账号信息，用于JWT认证
-- ORM模型: models/base.go -> User
-- ============================================================

CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL PRIMARY KEY,
    username   VARCHAR(50)  NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL,
    salt       VARCHAR(50)  NOT NULL,
    email      VARCHAR(100) DEFAULT '',
    nickname   VARCHAR(50)  DEFAULT '',
    avatar     VARCHAR(500) DEFAULT '',
    role       VARCHAR(50)  DEFAULT '',
    status     SMALLINT    DEFAULT 1 CHECK (status IN (0, 1)),
    created_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);

COMMENT ON TABLE users IS '系统用户表';
COMMENT ON COLUMN users.id IS '用户ID（自增主键）';
COMMENT ON COLUMN users.username IS '用户名（唯一）';
COMMENT ON COLUMN users.password IS '密码（SHA256加盐哈希）';
COMMENT ON COLUMN users.salt IS '密码盐值';
COMMENT ON COLUMN users.email IS '邮箱地址';
COMMENT ON COLUMN users.nickname IS '用户昵称';
COMMENT ON COLUMN users.avatar IS '头像URL';
COMMENT ON COLUMN users.status IS '状态：0-禁用，1-启用';

INSERT INTO "public"."users" ("id", "username", "password", "salt", "email", "nickname", "avatar", "role", "status", "created_at", "updated_at") VALUES (1, 'admin', '036caf3eabe694551939c75d3781f14042bbc9741561fd8b79edfeaf3ef1dc31', 'a1b2c3d4e5f6g7h8', 'admin@example.com', '超级管理员', '', 'super_admin', 1, '2026-05-20 02:57:53.774966', '2026-05-20 02:57:53.774966');

-- ============================================================
-- 第3步: 创建权限表（roles, permissions, role_permissions, user_roles）
-- 用途: RBAC 权限控制（用户-角色-权限多对多关联）
-- ORM模型: models/permission.go
-- 说明: 本步在 users 表之后创建，为后续步骤让出编号空间
-- ============================================================

-- 角色表
CREATE TABLE IF NOT EXISTS roles (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(50)  NOT NULL UNIQUE,
    display_name  VARCHAR(100) NOT NULL,
    description   VARCHAR(500) DEFAULT '',
    is_system     BOOLEAN     DEFAULT FALSE,
    priority      INT         DEFAULT 0,
    status        SMALLINT    DEFAULT 1 CHECK (status IN (0, 1)),
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_roles_name ON roles(name);
CREATE INDEX IF NOT EXISTS idx_roles_status ON roles(status);
CREATE INDEX IF NOT EXISTS idx_roles_priority ON roles(priority DESC);

COMMENT ON TABLE roles IS '系统角色表';
COMMENT ON COLUMN roles.name IS '角色标识（唯一，用于代码判断）';
COMMENT ON COLUMN roles.display_name IS '角色显示名称';
COMMENT ON COLUMN roles.is_system IS '是否系统内置角色（系统内置不可删除）';
COMMENT ON COLUMN roles.priority IS '优先级（数字越大权限越高，用于兼容旧 Role 字段）';

-- 权限表（树形结构，支持 parent_id 层级）
CREATE TABLE IF NOT EXISTS permissions (
    id           BIGSERIAL PRIMARY KEY,
    code         VARCHAR(100) NOT NULL UNIQUE,
    name         VARCHAR(100) NOT NULL,
    module       VARCHAR(50)  NOT NULL,
    action       VARCHAR(50)  DEFAULT '',
    description  VARCHAR(500) DEFAULT '',
    parent_id    BIGINT       DEFAULT 0,
    sort_order   INT         DEFAULT 0,
    is_system    BOOLEAN     DEFAULT FALSE,
    created_at   TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_permissions_code ON permissions(code);
CREATE INDEX IF NOT EXISTS idx_permissions_module ON permissions(module);
CREATE INDEX IF NOT EXISTS idx_permissions_parent ON permissions(parent_id);
CREATE INDEX IF NOT EXISTS idx_permissions_sort ON permissions(sort_order);

COMMENT ON TABLE permissions IS '权限点表';
COMMENT ON COLUMN permissions.code IS '权限标识（格式：模块:操作，如 user:read）';
COMMENT ON COLUMN permissions.module IS '所属模块（用于分组展示）';
COMMENT ON COLUMN permissions.action IS '操作类型（read/write/delete 等）';
COMMENT ON COLUMN permissions.parent_id IS '父权限ID（0表示顶级权限）';

-- 角色-权限关联表
CREATE TABLE IF NOT EXISTS role_permissions (
    id            BIGSERIAL PRIMARY KEY,
    role_id       BIGINT      NOT NULL,
    permission_id BIGINT      NOT NULL,
    created_by    BIGINT      DEFAULT 0,
    created_at    TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_role_permission UNIQUE (role_id, permission_id),
    CONSTRAINT fk_role_permissions_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_permissions_perm FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_role_perm_role ON role_permissions(role_id);
CREATE INDEX IF NOT EXISTS idx_role_perm_perm ON role_permissions(permission_id);
CREATE INDEX IF NOT EXISTS idx_role_perm_created_by ON role_permissions(created_by);

COMMENT ON TABLE role_permissions IS '角色-权限关联表';
COMMENT ON COLUMN role_permissions.role_id IS '角色ID';
COMMENT ON COLUMN role_permissions.permission_id IS '权限ID';
COMMENT ON COLUMN role_permissions.created_by IS '分配操作人ID';

-- 用户-角色关联表
CREATE TABLE IF NOT EXISTS user_roles (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT      NOT NULL,
    role_id      BIGINT      NOT NULL,
    created_by   BIGINT      DEFAULT 0,
    created_at   TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_user_role UNIQUE (user_id, role_id),
    CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_user_roles_user ON user_roles(user_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_role ON user_roles(role_id);
CREATE INDEX IF NOT EXISTS idx_user_roles_created_by ON user_roles(created_by);

COMMENT ON TABLE user_roles IS '用户-角色关联表';
COMMENT ON COLUMN user_roles.user_id IS '用户ID';
COMMENT ON COLUMN user_roles.created_by IS '分配操作人ID';

-- 路由-权限映射表（预留功能：用于自动权限验证中间件）
CREATE TABLE IF NOT EXISTS route_permissions (
    id              BIGSERIAL PRIMARY KEY,
    route_path      VARCHAR(200) NOT NULL,
    http_method     VARCHAR(10)  NOT NULL,
    permission_code VARCHAR(100) NOT NULL,
    description     VARCHAR(500) DEFAULT '',
    created_at      TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_route_method UNIQUE (route_path, http_method)
);

CREATE INDEX IF NOT EXISTS idx_route_path ON route_permissions(route_path);
CREATE INDEX IF NOT EXISTS idx_route_perm ON route_permissions(permission_code);

COMMENT ON TABLE route_permissions IS '路由-权限点映射表';
COMMENT ON COLUMN route_permissions.route_path IS 'API路由路径（不含前缀，如 /admin/users）';
COMMENT ON COLUMN route_permissions.http_method IS 'HTTP方法（GET/POST/PUT/DELETE）';
COMMENT ON COLUMN route_permissions.permission_code IS '所需权限标识';

-- ============================================================
-- 第4步: 微信用户信息表 (wechat_user_info)
-- 用途: 存储微信用户的关注信息、标签、来源等数据
-- ORM模型: models/wechat_user.go -> WechatUserInfo
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_user_info (
    id               BIGSERIAL    PRIMARY KEY,
    openid           VARCHAR(100) NOT NULL UNIQUE,
    unionid          VARCHAR(100) DEFAULT '',
    appid            VARCHAR(32)  NOT NULL,
    subscribe_status SMALLINT     DEFAULT 0,
    subscribe_time   BIGINT       DEFAULT 0,
    unsubscribe_time BIGINT       DEFAULT 0,
    remark           VARCHAR(200) DEFAULT '',
    blacklist_status SMALLINT     DEFAULT 0,
    tagid_list       VARCHAR(255) DEFAULT '',
    source           VARCHAR(50)  DEFAULT '',
    qr_scene         BIGINT       DEFAULT 0,
    qr_scene_str     VARCHAR(100) DEFAULT '',
    client_ip        VARCHAR(50)  DEFAULT '',
    language         VARCHAR(20)  NULL,
    last_visit_time  TIMESTAMP,
    created_at       TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_info_appid ON wechat_user_info(appid);
CREATE INDEX IF NOT EXISTS idx_user_info_sub_status ON wechat_user_info(subscribe_status);
CREATE INDEX IF NOT EXISTS idx_user_info_blacklist ON wechat_user_info(blacklist_status);
CREATE INDEX IF NOT EXISTS idx_user_info_sub_time ON wechat_user_info(subscribe_time DESC);
CREATE INDEX IF NOT EXISTS idx_user_info_visit_time ON wechat_user_info(last_visit_time DESC);
CREATE INDEX IF NOT EXISTS idx_user_info_source ON wechat_user_info(source);

COMMENT ON TABLE wechat_user_info IS '微信用户信息表';
COMMENT ON COLUMN wechat_user_info.id IS '主键ID（自增）';
COMMENT ON COLUMN wechat_user_info.openid IS '用户OpenID（唯一索引）';
COMMENT ON COLUMN wechat_user_info.unionid IS 'UnionID（多应用共用）';
COMMENT ON COLUMN wechat_user_info.appid IS '公众号AppID';
COMMENT ON COLUMN wechat_user_info.subscribe_status IS '关注状态：0-未关注，1-已关注';
COMMENT ON COLUMN wechat_user_info.subscribe_time IS '关注时间（Unix秒）';
COMMENT ON COLUMN wechat_user_info.unsubscribe_time IS '取消关注时间（Unix秒）';
COMMENT ON COLUMN wechat_user_info.tagid_list IS '标签ID列表（逗号分隔）';
COMMENT ON COLUMN wechat_user_info.blacklist_status IS '黑名单状态：0-正常，1-已拉黑';
COMMENT ON COLUMN wechat_user_info.source IS '关注来源';
COMMENT ON COLUMN wechat_user_info.language IS '用户语言（如 zh_CN）';

-- ============================================================
-- 第5步: 微信用户标签表 (wechat_user_tags + wechat_user_tag_relations)
-- 用途: 存储用户标签及用户-标签关联关系
-- ORM模型: models/wechat_user.go -> WechatUserTag / WechatUserTagRelation
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_user_tags (
    id         BIGSERIAL PRIMARY KEY,
    tag_id     BIGINT       NOT NULL,
    name       VARCHAR(50)  NOT NULL,
    count      INT          DEFAULT 0,
    remark     VARCHAR(200) DEFAULT '',
    created_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tags_tag_id ON wechat_user_tags(tag_id);
CREATE INDEX IF NOT EXISTS idx_user_tags_name ON wechat_user_tags(name);

COMMENT ON TABLE wechat_user_tags IS '微信用户标签表';
COMMENT ON COLUMN wechat_user_tags.id IS '本地自增主键';
COMMENT ON COLUMN wechat_user_tags.tag_id IS '微信标签ID';
COMMENT ON COLUMN wechat_user_tags.name IS '标签名称';
COMMENT ON COLUMN wechat_user_tags.count IS '此标签下粉丝数';

CREATE TABLE IF NOT EXISTS wechat_user_tag_relations (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT       NOT NULL,
    tag_id     BIGINT       NOT NULL,
    created_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_user_tag_rel UNIQUE (user_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_user_tag_rel_user_id ON wechat_user_tag_relations(user_id);
CREATE INDEX IF NOT EXISTS idx_user_tag_rel_tag ON wechat_user_tag_relations(tag_id);

COMMENT ON TABLE wechat_user_tag_relations IS '微信用户-标签关联表';
COMMENT ON COLUMN wechat_user_tag_relations.user_id IS '用户ID（关联 wechat_user_info.id）';
COMMENT ON COLUMN wechat_user_tag_relations.tag_id IS '标签ID';

-- ============================================================
-- 第5-1步: 每日用户统计表 (wechat_user_stat_daily)
-- 用途: 存储每日新增/取关用户统计数据
-- ORM模型: models/wechat_user.go -> WechatUserStatDaily
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_user_stat_daily (
    id           BIGSERIAL PRIMARY KEY,
    date         VARCHAR(10)  NOT NULL,
    new_count    BIGINT       DEFAULT 0,
    unsub_count  BIGINT       DEFAULT 0,
    source_stats TEXT         DEFAULT NULL,
    created_at   TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_stat_daily_date UNIQUE (date)
);

COMMENT ON TABLE wechat_user_stat_daily IS '每日用户统计表';
COMMENT ON COLUMN wechat_user_stat_daily.date IS '日期 YYYY-MM-DD';
COMMENT ON COLUMN wechat_user_stat_daily.new_count IS '新增用户数';
COMMENT ON COLUMN wechat_user_stat_daily.unsub_count IS '取消关注数';
COMMENT ON COLUMN wechat_user_stat_daily.source_stats IS '关注来源统计（JSON 字符串）';

-- ============================================================
-- 第6步: 创建微信消息表 (wechat_message)
-- 用途: 存储接收到的微信消息和事件
-- ORM模型: models/wechat_message.go -> WechatMessage
-- 注意: "precision" 是 PG 保留字，必须加双引号
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_message (
    id              BIGSERIAL PRIMARY KEY,
    msg_id          VARCHAR(64)  DEFAULT '',
    to_username     VARCHAR(64)  NOT NULL,
    from_username   VARCHAR(64)  NOT NULL,
    create_time     BIGINT       DEFAULT 0,
    msg_type        VARCHAR(20)  NOT NULL,
    content         TEXT         DEFAULT '',
    media_id        VARCHAR(100) DEFAULT '',
    thumb_media_id  VARCHAR(100) DEFAULT '',
    pic_url         VARCHAR(500) DEFAULT '',
    format          VARCHAR(20)  DEFAULT '',
    recognition     VARCHAR(500) DEFAULT '',
    location_x      DOUBLE PRECISION DEFAULT 0,
    location_y      DOUBLE PRECISION DEFAULT 0,
    scale           DOUBLE PRECISION DEFAULT 0,
    label           VARCHAR(200) DEFAULT '',
    title           VARCHAR(200) DEFAULT '',
    description     TEXT         DEFAULT '',
    url             VARCHAR(500) DEFAULT '',
    event           VARCHAR(50)  DEFAULT '',
    event_key       VARCHAR(128) DEFAULT '',
    ticket          VARCHAR(200) DEFAULT '',
    latitude        DOUBLE PRECISION DEFAULT 0,
    longitude       DOUBLE PRECISION DEFAULT 0,
    "precision"     DOUBLE PRECISION DEFAULT 0,
    status          VARCHAR(50)  DEFAULT '',
    processed       SMALLINT    DEFAULT 0 CHECK (processed IN (0, 1)),
    process_result  VARCHAR(500) DEFAULT '',
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_wechat_msg_msg_id ON wechat_message(msg_id);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_from_user ON wechat_message(from_username);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_msg_type ON wechat_message(msg_type);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_event ON wechat_message(event);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_processed ON wechat_message(processed);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_created ON wechat_message(created_at);
CREATE INDEX IF NOT EXISTS idx_wechat_msg_from_user_created ON wechat_message(from_username, created_at DESC);

COMMENT ON TABLE wechat_message IS '微信消息和事件记录表';
COMMENT ON COLUMN wechat_message.msg_id IS '消息ID（字符串，兼容事件无MsgId的场景）';
COMMENT ON COLUMN wechat_message.to_username IS '开发者微信号';
COMMENT ON COLUMN wechat_message.from_username IS '发送方OpenID';
COMMENT ON COLUMN wechat_message.create_time IS '微信服务器收到消息的时间戳（Unix秒）';
COMMENT ON COLUMN wechat_message.msg_type IS '消息类型（text/image/voice/video/location/link/event）';
COMMENT ON COLUMN wechat_message.content IS '消息内容';
COMMENT ON COLUMN wechat_message.media_id IS '媒体ID';
COMMENT ON COLUMN wechat_message.thumb_media_id IS '缩略图媒体ID（视频/小视频消息）';
COMMENT ON COLUMN wechat_message.pic_url IS '图片链接';
COMMENT ON COLUMN wechat_message.format IS '语音格式';
COMMENT ON COLUMN wechat_message.recognition IS '语音识别结果';
COMMENT ON COLUMN wechat_message.location_x IS '地理位置纬度';
COMMENT ON COLUMN wechat_message.location_y IS '地理位置经度';
COMMENT ON COLUMN wechat_message.scale IS '地图缩放比例';
COMMENT ON COLUMN wechat_message.label IS '地理位置信息';
COMMENT ON COLUMN wechat_message.event IS '事件类型（subscribe/unsubscribe/CLICK/VIEW等）';
COMMENT ON COLUMN wechat_message.event_key IS '事件KEY值';
COMMENT ON COLUMN wechat_message.ticket IS '二维码ticket';
COMMENT ON COLUMN wechat_message.latitude IS '地理位置纬度（事件）';
COMMENT ON COLUMN wechat_message.longitude IS '地理位置经度（事件）';
COMMENT ON COLUMN wechat_message."precision" IS '地理位置精度';
COMMENT ON COLUMN wechat_message.status IS '模板消息发送状态（事件回调）';
COMMENT ON COLUMN wechat_message.processed IS '处理状态：0-未处理，1-已处理';
COMMENT ON COLUMN wechat_message.process_result IS '处理结果描述';

-- ============================================================
-- 第7步: 创建微信回复消息表 (wechat_reply_message)
-- 用途: 存储发送给用户的回复消息
-- ORM模型: models/wechat_message.go -> WechatReplyMessage
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_reply_message (
    id          BIGSERIAL PRIMARY KEY,
    to_user     VARCHAR(64)  NOT NULL,
    from_user   VARCHAR(64)  NOT NULL,
    msg_type    VARCHAR(20)  NOT NULL,
    content     TEXT         DEFAULT '',
    in_reply_to VARCHAR(100) DEFAULT '',
    created_at  TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_wechat_reply_to_user ON wechat_reply_message(to_user);
CREATE INDEX IF NOT EXISTS idx_wechat_reply_in_reply_to ON wechat_reply_message(in_reply_to);
CREATE INDEX IF NOT EXISTS idx_wechat_reply_created ON wechat_reply_message(created_at);

COMMENT ON TABLE wechat_reply_message IS '微信回复消息记录表';
COMMENT ON COLUMN wechat_reply_message.to_user IS '接收方账号（用户OpenID）';
COMMENT ON COLUMN wechat_reply_message.from_user IS '发送方账号（公众号）';
COMMENT ON COLUMN wechat_reply_message.msg_type IS '消息类型';
COMMENT ON COLUMN wechat_reply_message.content IS '回复内容';
COMMENT ON COLUMN wechat_reply_message.in_reply_to IS '回复的消息ID';

-- ============================================================
-- 第8步: 创建微信模板消息记录表 (wechat_template_message)
-- 用途: 存储模板消息发送记录
-- ORM模型: models/template.go -> WechatTemplateMessage
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_template_message (
    id              BIGSERIAL PRIMARY KEY,
    openid          VARCHAR(64)  NOT NULL,
    template_id     VARCHAR(100) NOT NULL,
    template_msg_id VARCHAR(100) DEFAULT '',
    url             VARCHAR(500) DEFAULT '',
    miniprogram     VARCHAR(500) DEFAULT '',
    top_color       VARCHAR(20)  DEFAULT '#000000',
    data            TEXT         NOT NULL,
    status          SMALLINT    DEFAULT 0 CHECK (status IN (0, 1, 2)),
    errcode         INT         DEFAULT 0,
    errmsg          VARCHAR(200) DEFAULT '',
    send_time       TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_wechat_tpl_msg_openid ON wechat_template_message(openid);
CREATE INDEX IF NOT EXISTS idx_wechat_tpl_msg_tid ON wechat_template_message(template_id);
CREATE INDEX IF NOT EXISTS idx_wechat_tpl_msg_status ON wechat_template_message(status);
CREATE INDEX IF NOT EXISTS idx_wechat_tpl_msg_sendtime ON wechat_template_message(send_time);
CREATE INDEX IF NOT EXISTS idx_wechat_tpl_msg_openid_status ON wechat_template_message(openid, status);

COMMENT ON TABLE wechat_template_message IS '微信模板消息发送记录表';
COMMENT ON COLUMN wechat_template_message.openid IS '用户OpenID';
COMMENT ON COLUMN wechat_template_message.template_id IS '模板ID';
COMMENT ON COLUMN wechat_template_message.template_msg_id IS '微信返回的消息ID';
COMMENT ON COLUMN wechat_template_message.url IS '点击详情跳转链接';
COMMENT ON COLUMN wechat_template_message.miniprogram IS '小程序配置（JSON字符串）';
COMMENT ON COLUMN wechat_template_message.top_color IS '顶部颜色（已废弃）';
COMMENT ON COLUMN wechat_template_message.data IS '模板数据（JSON）';
COMMENT ON COLUMN wechat_template_message.status IS '状态：0-待发送，1-已发送，2-发送失败';
COMMENT ON COLUMN wechat_template_message.errcode IS '微信错误码';
COMMENT ON COLUMN wechat_template_message.errmsg IS '错误信息';
COMMENT ON COLUMN wechat_template_message.send_time IS '发送时间';

-- ============================================================
-- 第9步: 创建微信模板配置表 (wechat_template)
-- 用途: 存储微信模板消息的模板配置信息
-- ORM模型: models/template.go -> WechatTemplate
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_template (
    id               BIGSERIAL PRIMARY KEY,
    template_id      VARCHAR(100) NOT NULL,
    title            VARCHAR(100) DEFAULT '',
    primary_industry VARCHAR(50)  DEFAULT '',
    deputy_industry  VARCHAR(50)  DEFAULT '',
    content          TEXT         DEFAULT '',
    example          TEXT         DEFAULT '',
    appid            VARCHAR(32)  NOT NULL,
    status           SMALLINT    DEFAULT 1 CHECK (status IN (0, 1)),
    created_at       TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_wechat_template_id UNIQUE (template_id)
);

CREATE INDEX IF NOT EXISTS idx_wechat_tpl_appid ON wechat_template(appid);
CREATE INDEX IF NOT EXISTS idx_wechat_tpl_status ON wechat_template(status);

COMMENT ON TABLE wechat_template IS '微信模板消息配置表';
COMMENT ON COLUMN wechat_template.template_id IS '模板ID（唯一）';
COMMENT ON COLUMN wechat_template.title IS '模板标题';
COMMENT ON COLUMN wechat_template.primary_industry IS '主营行业';
COMMENT ON COLUMN wechat_template.deputy_industry IS '副营行业';
COMMENT ON COLUMN wechat_template.content IS '模板内容';
COMMENT ON COLUMN wechat_template.example IS '模板示例';
COMMENT ON COLUMN wechat_template.appid IS '所属公众号AppID';
COMMENT ON COLUMN wechat_template.status IS '状态：0-禁用，1-启用';

-- ============================================================
-- 第10步: 创建微信菜单表 (wechat_menu)
-- 用途: 存储自定义菜单的配置信息
-- ORM模型: models/menu.go -> WechatMenu
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_menu (
    id            BIGSERIAL PRIMARY KEY,
    menu_name     VARCHAR(50)  NOT NULL,
    menu_type     VARCHAR(20)  DEFAULT '',
    menu_key      VARCHAR(128) DEFAULT '',
    menu_url      VARCHAR(500) DEFAULT '',
    appid         VARCHAR(50)  DEFAULT '',
    pagepath      VARCHAR(200) DEFAULT '',
    media_id      VARCHAR(100) DEFAULT '',
    notify_msg    VARCHAR(200) DEFAULT '',
    parent_id     BIGINT       DEFAULT 0,
    sort_order    INT          DEFAULT 0,
    status        SMALLINT    DEFAULT 1 CHECK (status IN (0, 1)),
    is_published  SMALLINT    DEFAULT 0 CHECK (is_published IN (0, 1)),
    match_rule    TEXT,
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_menu_parent ON wechat_menu(parent_id);
CREATE INDEX IF NOT EXISTS idx_menu_status ON wechat_menu(status);
CREATE INDEX IF NOT EXISTS idx_menu_published ON wechat_menu(is_published);
CREATE INDEX IF NOT EXISTS idx_menu_sort ON wechat_menu(sort_order);
CREATE INDEX IF NOT EXISTS idx_menu_parent_sort ON wechat_menu(parent_id, sort_order);

COMMENT ON TABLE wechat_menu IS '微信自定义菜单表';
COMMENT ON COLUMN wechat_menu.menu_name IS '菜单名称';
COMMENT ON COLUMN wechat_menu.menu_type IS '菜单类型：click/view/miniprogram等';
COMMENT ON COLUMN wechat_menu.menu_key IS '菜单KEY值（click类型）';
COMMENT ON COLUMN wechat_menu.menu_url IS '跳转URL（view类型）';
COMMENT ON COLUMN wechat_menu.appid IS '小程序appid';
COMMENT ON COLUMN wechat_menu.pagepath IS '小程序页面路径';
COMMENT ON COLUMN wechat_menu.parent_id IS '父菜单ID（0为顶级菜单）';
COMMENT ON COLUMN wechat_menu.sort_order IS '排序（越小越靠前）';
COMMENT ON COLUMN wechat_menu.status IS '状态：0-禁用，1-启用';
COMMENT ON COLUMN wechat_menu.is_published IS '是否已发布到微信：0-未发布，1-已发布';
COMMENT ON COLUMN wechat_menu.match_rule IS '个性化菜单匹配规则（JSON）';

-- ============================================================
-- 第11步: 创建微信素材表 (wechat_material)
-- 用途: 存储微信素材的元数据信息
-- ORM模型: models/material.go -> Material
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_material (
    id            BIGSERIAL PRIMARY KEY,
    media_id      VARCHAR(100) DEFAULT '',
    name          VARCHAR(200) NOT NULL,
    media_type    VARCHAR(20)  DEFAULT '',
    is_temporary  BOOLEAN      DEFAULT FALSE,       -- 是否临时素材（FALSE = 永久素材）
    expires_at    TIMESTAMP,                        -- 临时素材过期时间（3天后，永久素材 NULL）
    url           VARCHAR(500) DEFAULT '',
    thumb_url     VARCHAR(500) DEFAULT '',
    local_path    VARCHAR(500) DEFAULT '',
    title         VARCHAR(200) DEFAULT '',
    description   TEXT         DEFAULT '',
    introduction  TEXT         DEFAULT '',
    file_size     BIGINT       DEFAULT 0,
    width         INT          DEFAULT 0,
    height        INT          DEFAULT 0,
    duration      INT          DEFAULT 0,
    article_count INT          DEFAULT 0,
    appid         VARCHAR(32)  NOT NULL,
    update_time   TIMESTAMP,
    created_at    TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_material_media_id UNIQUE (media_id)
);

CREATE INDEX IF NOT EXISTS idx_material_media_id ON wechat_material(media_id);
CREATE INDEX IF NOT EXISTS idx_material_type ON wechat_material(media_type);
CREATE INDEX IF NOT EXISTS idx_material_temporary ON wechat_material(is_temporary);
CREATE INDEX IF NOT EXISTS idx_material_expires ON wechat_material(expires_at) WHERE expires_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_material_appid ON wechat_material(appid);
CREATE INDEX IF NOT EXISTS idx_material_update ON wechat_material(update_time DESC);
CREATE INDEX IF NOT EXISTS idx_material_created ON wechat_material(created_at DESC);

COMMENT ON TABLE wechat_material IS '微信素材信息表';
COMMENT ON COLUMN wechat_material.media_id IS '微信素材ID';
COMMENT ON COLUMN wechat_material.name IS '素材名称';
COMMENT ON COLUMN wechat_material.media_type IS '素材类型：image/video/voice/news/thumb';
COMMENT ON COLUMN wechat_material.is_temporary IS '是否临时素材（FALSE=永久素材，TRUE=临时素材）';
COMMENT ON COLUMN wechat_material.expires_at IS '临时素材过期时间（上传时间+72小时，永久素材为NULL）';
COMMENT ON COLUMN wechat_material.url IS '永久素材URL';
COMMENT ON COLUMN wechat_material.local_path IS '本地存储路径';
COMMENT ON COLUMN wechat_material.appid IS '所属公众号AppID';
COMMENT ON COLUMN wechat_material.update_time IS '微信服务器更新时间';
COMMENT ON COLUMN wechat_material.description IS '素材描述';

-- ============================================================
-- 迁移脚本：为已有 wechat_material 表添加 is_temporary / expires_at 列
-- 如果表已存在但缺少这两列，请执行以下 ALTER TABLE：
-- ============================================================

-- ALTER TABLE wechat_material ADD COLUMN IF NOT EXISTS is_temporary BOOLEAN DEFAULT FALSE;
-- ALTER TABLE wechat_material ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP;
-- CREATE INDEX IF NOT EXISTS idx_material_temporary ON wechat_material(is_temporary);
-- CREATE INDEX IF NOT EXISTS idx_material_expires ON wechat_material(expires_at) WHERE expires_at IS NOT NULL;

-- ============================================================
-- 第12步: 创建关键词回复表 (wechat_keyword_reply)
-- 用途: 存储关键词自动回复规则
-- ORM模型: models/keyword_reply.go -> KeywordReply
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_keyword_reply (
    id          BIGSERIAL PRIMARY KEY,
    keyword     VARCHAR(100) NOT NULL,
    match_type  SMALLINT    DEFAULT 1 CHECK (match_type IN (1, 2)),
    reply_type  VARCHAR(20)  DEFAULT '',
    content     TEXT         DEFAULT '',
    media_id    VARCHAR(100) DEFAULT '',
    title       VARCHAR(200) DEFAULT '',
    description TEXT         DEFAULT '',
    pic_url     VARCHAR(500) DEFAULT '',
    url         VARCHAR(500) DEFAULT '',
    sort_order  INT          DEFAULT 0,
    status      SMALLINT    DEFAULT 1 CHECK (status IN (0, 1)),
    hit_count   BIGINT       DEFAULT 0,
    appid       VARCHAR(32)  NOT NULL,
    created_at  TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_keyword_keyword ON wechat_keyword_reply(keyword);
CREATE INDEX IF NOT EXISTS idx_keyword_match ON wechat_keyword_reply(match_type);
CREATE INDEX IF NOT EXISTS idx_keyword_status ON wechat_keyword_reply(status);
CREATE INDEX IF NOT EXISTS idx_keyword_appid ON wechat_keyword_reply(appid);
CREATE INDEX IF NOT EXISTS idx_keyword_sort ON wechat_keyword_reply(sort_order, status);
CREATE INDEX IF NOT EXISTS idx_keyword_hit ON wechat_keyword_reply(hit_count DESC);

COMMENT ON TABLE wechat_keyword_reply IS '关键词回复规则表';
COMMENT ON COLUMN wechat_keyword_reply.keyword IS '关键词';
COMMENT ON COLUMN wechat_keyword_reply.match_type IS '匹配类型：1-精确匹配，2-模糊匹配';
COMMENT ON COLUMN wechat_keyword_reply.reply_type IS '回复类型：text/news/image/voice/video';
COMMENT ON COLUMN wechat_keyword_reply.content IS '回复内容（文本）';
COMMENT ON COLUMN wechat_keyword_reply.media_id IS '素材ID（图文/图片/语音/视频）';
COMMENT ON COLUMN wechat_keyword_reply.status IS '状态：0-禁用，1-启用';
COMMENT ON COLUMN wechat_keyword_reply.hit_count IS '命中次数';
COMMENT ON COLUMN wechat_keyword_reply.appid IS '所属公众号AppID';

-- ============================================================
-- 第13步: 创建带参数二维码表 (wechat_qrcode)
-- 用途: 存储永久二维码数据（临时二维码仅存 Redis）
-- ORM模型: models/wechat_extra.go -> QRCode
-- 说明: 临时二维码(TTL)由 Redis 自动过期处理，不写入此表
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_qrcode (
    id              BIGSERIAL PRIMARY KEY,
    scene_id        BIGINT      DEFAULT 0,
    scene_str       VARCHAR(64)  DEFAULT '',
    action_name     VARCHAR(30)  NOT NULL,
    qr_type         SMALLINT    NOT NULL CHECK (qr_type IN (1, 2)),
    ticket          VARCHAR(200) NOT NULL,
    url             VARCHAR(500) DEFAULT '',
    expire_seconds  INT         DEFAULT 0,
    expires_at      TIMESTAMP    DEFAULT NULL,
    used_count      INT         DEFAULT 0,
    remark          VARCHAR(200) DEFAULT '',
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_qrcode_ticket ON wechat_qrcode(ticket);
CREATE UNIQUE INDEX IF NOT EXISTS idx_qrcode_scene_id ON wechat_qrcode(scene_id) WHERE scene_id > 0;
CREATE UNIQUE INDEX IF NOT EXISTS idx_qrcode_scene_str ON wechat_qrcode(scene_str) WHERE scene_str != '';
CREATE INDEX IF NOT EXISTS idx_qrcode_qr_type ON wechat_qrcode(qr_type);
CREATE INDEX IF NOT EXISTS idx_qrcode_created ON wechat_qrcode(created_at DESC);

COMMENT ON TABLE wechat_qrcode IS '微信带参数二维码表（永久二维码持久化存储）';
COMMENT ON COLUMN wechat_qrcode.scene_id IS '场景值ID（1-100000，带唯一索引去重）';
COMMENT ON COLUMN wechat_qrcode.scene_str IS '场景值字符串（最长64字符，带唯一索引去重）';
COMMENT ON COLUMN wechat_qrcode.action_name IS '动作类型：QR_LIMIT_SCENE / QR_LIMIT_STR_SCENE';
COMMENT ON COLUMN wechat_qrcode.qr_type IS '二维码类型：1-临时，2-永久';
COMMENT ON COLUMN wechat_qrcode.ticket IS '微信返回的二维码票据（唯一）';
COMMENT ON COLUMN wechat_qrcode.used_count IS '扫码次数（从 Redis 原子计数器同步）';

-- ============================================================
-- 第13步补充: 创建临时二维码 ID 序列（代替 Redis INCR，持久化不丢失）
-- 用途: 临时二维码自增 ID 从 10,000,000 起步，与永久二维码 BIGSERIAL(1) 隔离
-- ============================================================
CREATE SEQUENCE IF NOT EXISTS wechat_temp_qrcode_id_seq START WITH 10000000;

-- ============================================================
-- 第14步: 创建二维码扫码日志表 (wechat_qrcode_scan_log)
-- 用途: 存储永久二维码的扫码日志（临时二维码扫码日志存 Redis ZSet）
-- ORM模型: models/wechat_extra.go -> QRCodeScanLog
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_qrcode_scan_log (
    id              BIGSERIAL PRIMARY KEY,
    qrcode_id       BIGINT      NOT NULL,
    openid          VARCHAR(100) NOT NULL,
    scan_time       TIMESTAMP    NOT NULL,
    scene_id        BIGINT      DEFAULT 0,
    scene_str       VARCHAR(64)  DEFAULT '',
    event_type      VARCHAR(20)  DEFAULT 'SCAN',
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_qrcode_scan_qid ON wechat_qrcode_scan_log(qrcode_id);
CREATE INDEX IF NOT EXISTS idx_qrcode_scan_openid ON wechat_qrcode_scan_log(openid);
CREATE INDEX IF NOT EXISTS idx_qrcode_scan_time ON wechat_qrcode_scan_log(scan_time DESC);
CREATE INDEX IF NOT EXISTS idx_qrcode_scan_created ON wechat_qrcode_scan_log(created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_qrcode_scan_dedup ON wechat_qrcode_scan_log(qrcode_id, openid, scan_time);

COMMENT ON TABLE wechat_qrcode_scan_log IS '二维码扫码日志表（永久二维码）';
COMMENT ON COLUMN wechat_qrcode_scan_log.qrcode_id IS '关联的二维码ID';
COMMENT ON COLUMN wechat_qrcode_scan_log.openid IS '扫码用户OpenID';
COMMENT ON COLUMN wechat_qrcode_scan_log.scan_time IS '扫码时间';
COMMENT ON COLUMN wechat_qrcode_scan_log.event_type IS '事件类型：subscribe / SCAN';
COMMENT ON COLUMN wechat_qrcode_scan_log.scene_id IS '冗余场景ID（方便查询）';
COMMENT ON COLUMN wechat_qrcode_scan_log.scene_str IS '冗余场景字符串（方便查询）';

-- ============================================================
-- 第15步: 创建OAuth授权状态表 (wechat_oauth_state)
-- 用途: 存储网页授权OAuth的状态码和授权记录
-- ORM模型: models/wechat_extra.go -> OAuthState
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_oauth_state (
    id           BIGSERIAL PRIMARY KEY,
    state        VARCHAR(64)  NOT NULL,
    redirect_uri VARCHAR(500) DEFAULT '',
    scope        VARCHAR(50)  DEFAULT '',
    code         VARCHAR(100) DEFAULT '',
    openid       VARCHAR(100) DEFAULT '',
    is_used      BOOLEAN     DEFAULT FALSE,
    expires_at   TIMESTAMP    DEFAULT NULL,
    created_at   TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_oauth_state UNIQUE (state)
);

CREATE INDEX IF NOT EXISTS idx_oauth_openid ON wechat_oauth_state(openid);
CREATE INDEX IF NOT EXISTS idx_oauth_expires ON wechat_oauth_state(expires_at);
CREATE INDEX IF NOT EXISTS idx_oauth_is_used ON wechat_oauth_state(is_used);
CREATE INDEX IF NOT EXISTS idx_oauth_created ON wechat_oauth_state(created_at DESC);

COMMENT ON TABLE wechat_oauth_state IS 'OAuth网页授权状态表';
COMMENT ON COLUMN wechat_oauth_state.state IS 'OAuth状态码（唯一，用于防CSRF）';
COMMENT ON COLUMN wechat_oauth_state.redirect_uri IS '授权回调地址';
COMMENT ON COLUMN wechat_oauth_state.scope IS '授权作用域：snsapi_base/snsapi_userinfo';
COMMENT ON COLUMN wechat_oauth_state.code IS '授权码';
COMMENT ON COLUMN wechat_oauth_state.openid IS '用户OpenID（授权完成后填充）';
COMMENT ON COLUMN wechat_oauth_state.is_used IS '是否已使用（防止重复回调）';
COMMENT ON COLUMN wechat_oauth_state.expires_at IS '过期时间';

-- ============================================================
-- 第16步: 创建微信服务器IP表 (wechat_server_ip)
-- 用途: 存储微信服务器IP白名单
-- ORM模型: models/wechat_extra.go -> ServerIP
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_server_ip (
    id         BIGSERIAL PRIMARY KEY,
    ip_address VARCHAR(50) NOT NULL,
    ip_type    INT         DEFAULT 1,
    created_at TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP   DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_server_ip UNIQUE (ip_address, ip_type)
);

CREATE INDEX IF NOT EXISTS idx_server_ip_type ON wechat_server_ip(ip_type);

COMMENT ON TABLE wechat_server_ip IS '微信服务器IP白名单表';
COMMENT ON COLUMN wechat_server_ip.ip_address IS 'IP地址';
COMMENT ON COLUMN wechat_server_ip.ip_type IS 'IP类型：1-回调IP，2-API IP';

-- ============================================================
-- 第17步: 创建用户地理位置表 (wechat_user_location)
-- 用途: 存储用户上报的地理位置信息
-- ORM模型: models/wechat_extra.go -> UserLocation
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_user_location (
    id            BIGSERIAL PRIMARY KEY,
    openid        VARCHAR(100) NOT NULL,
    latitude      DOUBLE PRECISION DEFAULT 0,
    longitude     DOUBLE PRECISION DEFAULT 0,
    "precision"   DOUBLE PRECISION DEFAULT 0,
    location_type INT             DEFAULT 0,
    scale         DOUBLE PRECISION DEFAULT 0,
    label         VARCHAR(200)    DEFAULT '',
    address       VARCHAR(500)    DEFAULT '',
    province      VARCHAR(100)    DEFAULT '',
    city          VARCHAR(100)    DEFAULT '',
    district      VARCHAR(100)    DEFAULT '',
    street        VARCHAR(200)    DEFAULT '',
    report_time   BIGINT          DEFAULT 0,
    created_at    TIMESTAMP       DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP       DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_loc_openid ON wechat_user_location(openid);
CREATE INDEX IF NOT EXISTS idx_user_loc_report ON wechat_user_location(report_time DESC);
CREATE INDEX IF NOT EXISTS idx_user_loc_created ON wechat_user_location(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_user_loc_openid_report ON wechat_user_location(openid, report_time DESC);

COMMENT ON TABLE wechat_user_location IS '用户地理位置记录表';
COMMENT ON COLUMN wechat_user_location.openid IS '用户OpenID';
COMMENT ON COLUMN wechat_user_location.latitude IS '纬度';
COMMENT ON COLUMN wechat_user_location.longitude IS '经度';
COMMENT ON COLUMN wechat_user_location."precision" IS '精度';
COMMENT ON COLUMN wechat_user_location.location_type IS '位置类型';
COMMENT ON COLUMN wechat_user_location.label IS '位置标签';
COMMENT ON COLUMN wechat_user_location.address IS '详细地址';
COMMENT ON COLUMN wechat_user_location.report_time IS '上报时间（Unix秒）';

-- ============================================================
-- 第18步: 创建对话会话表 (wechat_conversation_session)
-- 用途: 存储用户与客服的对话会话信息
-- ORM模型: models/conversation.go -> ConversationSession
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_conversation_session (
    id              BIGSERIAL PRIMARY KEY,
    session_id      VARCHAR(64)  NOT NULL UNIQUE,
    openid          VARCHAR(64)  NOT NULL,
    appid           VARCHAR(32)  NOT NULL,
    session_type    SMALLINT    DEFAULT 1 CHECK (session_type IN (1, 2)),
    status          SMALLINT    DEFAULT 1 CHECK (status IN (0, 1, 2)),
    priority        SMALLINT    DEFAULT 0 CHECK (priority IN (0, 1, 2)),
    staff_id        VARCHAR(64)  DEFAULT '',
    admin_id        BIGINT      DEFAULT 0,
    topic           VARCHAR(200) DEFAULT '',
    first_msg_id    BIGINT      DEFAULT 0,
    last_msg_id     BIGINT      DEFAULT 0,
    message_count   INT         DEFAULT 0,
    source          VARCHAR(50)  DEFAULT '',
    tags            VARCHAR(200) DEFAULT '',
    remark          TEXT         DEFAULT '',
    opened_at       TIMESTAMP    NOT NULL,
    closed_at       TIMESTAMP    DEFAULT NULL,
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_conv_session_openid ON wechat_conversation_session(openid);
CREATE INDEX IF NOT EXISTS idx_conv_session_status ON wechat_conversation_session(status);
CREATE INDEX IF NOT EXISTS idx_conv_session_priority ON wechat_conversation_session(priority);
CREATE INDEX IF NOT EXISTS idx_conv_session_staff ON wechat_conversation_session(staff_id);
CREATE INDEX IF NOT EXISTS idx_conv_session_opened ON wechat_conversation_session(opened_at DESC);
CREATE INDEX IF NOT EXISTS idx_conv_session_openid_status ON wechat_conversation_session(openid, status);
CREATE INDEX IF NOT EXISTS idx_conv_session_status_opened ON wechat_conversation_session(status, opened_at);

COMMENT ON TABLE wechat_conversation_session IS '微信对话会话表';
COMMENT ON COLUMN wechat_conversation_session.session_id IS '会话ID（唯一标识）';
COMMENT ON COLUMN wechat_conversation_session.openid IS '用户OpenID';
COMMENT ON COLUMN wechat_conversation_session.appid IS '公众号AppID';
COMMENT ON COLUMN wechat_conversation_session.session_type IS '会话类型：1-客服会话，2-智能会话';
COMMENT ON COLUMN wechat_conversation_session.status IS '会话状态：0-已关闭，1-进行中，2-等待中';
COMMENT ON COLUMN wechat_conversation_session.priority IS '优先级：0-普通，1-高，2-紧急';
COMMENT ON COLUMN wechat_conversation_session.staff_id IS '客服人员ID';
COMMENT ON COLUMN wechat_conversation_session.admin_id IS '管理员ID';
COMMENT ON COLUMN wechat_conversation_session.topic IS '会话主题';
COMMENT ON COLUMN wechat_conversation_session.source IS '来源渠道';

-- ============================================================
-- 第19步: 创建对话消息表 (wechat_conversation_message)
-- 用途: 存储对话消息内容
-- ORM模型: models/conversation.go -> ConversationMessage
-- 注意: 本表无 updated_at 列，不参与第26步触发器循环
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_conversation_message (
    id              BIGSERIAL PRIMARY KEY,
    session_id      VARCHAR(64)  NOT NULL,
    msg_id          BIGINT      DEFAULT 0,
    openid          VARCHAR(64)  NOT NULL,
    appid           VARCHAR(32)  NOT NULL,
    msg_type        VARCHAR(20)  NOT NULL,
    content         TEXT         DEFAULT '',
    media_id        VARCHAR(100) DEFAULT '',
    pic_url         VARCHAR(500) DEFAULT '',
    format          VARCHAR(20)  DEFAULT '',
    recognition     TEXT         DEFAULT '',
    location_x      DOUBLE PRECISION DEFAULT 0,
    location_y      DOUBLE PRECISION DEFAULT 0,
    scale           DOUBLE PRECISION DEFAULT 0,
    label           VARCHAR(200) DEFAULT '',
    title           VARCHAR(200) DEFAULT '',
    description     TEXT         DEFAULT '',
    url             VARCHAR(500) DEFAULT '',
    duration        INT         DEFAULT 0,
    sender_type     SMALLINT    DEFAULT 1 CHECK (sender_type IN (1, 2, 3)),
    sender_id       VARCHAR(64)  DEFAULT '',
    reply_to_id     BIGINT      DEFAULT 0,
    is_read         BOOLEAN     DEFAULT FALSE,
    is_replied      BOOLEAN     DEFAULT FALSE,
    reply_type      VARCHAR(20)  DEFAULT '',
    reply_content   TEXT         DEFAULT '',
    sent_at         TIMESTAMP    NOT NULL,
    read_at         TIMESTAMP    DEFAULT NULL,
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_conv_msg_session ON wechat_conversation_message(session_id);
CREATE INDEX IF NOT EXISTS idx_conv_msg_openid ON wechat_conversation_message(openid);
CREATE INDEX IF NOT EXISTS idx_conv_msg_type ON wechat_conversation_message(msg_type);
CREATE INDEX IF NOT EXISTS idx_conv_msg_sender ON wechat_conversation_message(sender_type);
CREATE INDEX IF NOT EXISTS idx_conv_msg_created ON wechat_conversation_message(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_conv_msg_unread ON wechat_conversation_message(session_id, is_read);

COMMENT ON TABLE wechat_conversation_message IS '微信对话消息表';
COMMENT ON COLUMN wechat_conversation_message.msg_type IS '消息类型：text/image/voice/video/location/link';
COMMENT ON COLUMN wechat_conversation_message.sender_type IS '发送者类型：1-用户，2-客服，3-系统';
COMMENT ON COLUMN wechat_conversation_message.recognition IS '语音识别结果';
COMMENT ON COLUMN wechat_conversation_message.is_read IS '是否已读';
COMMENT ON COLUMN wechat_conversation_message.is_replied IS '是否已回复';

-- ============================================================
-- 第20步: 创建对话异常表 (wechat_conversation_exception)
-- 用途: 存储对话过程中的异常记录
-- ORM模型: models/conversation.go -> ConversationException
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_conversation_exception (
    id              BIGSERIAL PRIMARY KEY,
    session_id      VARCHAR(64)  NOT NULL,
    openid          VARCHAR(64)  NOT NULL,
    exception_type  SMALLINT    DEFAULT 1 CHECK (exception_type IN (1, 2, 3, 4)),
    level           SMALLINT    DEFAULT 1 CHECK (level IN (1, 2, 3)),
    content         TEXT         NOT NULL,
    error_code      VARCHAR(50)  DEFAULT '',
    error_msg       TEXT         DEFAULT '',
    stack_trace     TEXT         DEFAULT '',
    context         TEXT         DEFAULT '',
    status          SMALLINT    DEFAULT 0 CHECK (status IN (0, 1, 2, 3)),
    handler_id      VARCHAR(64)  DEFAULT '',
    handle_note     TEXT         DEFAULT '',
    handled_at      TIMESTAMP    DEFAULT NULL,
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_conv_ex_session ON wechat_conversation_exception(session_id);
CREATE INDEX IF NOT EXISTS idx_conv_ex_type ON wechat_conversation_exception(exception_type);
CREATE INDEX IF NOT EXISTS idx_conv_ex_level ON wechat_conversation_exception(level);
CREATE INDEX IF NOT EXISTS idx_conv_ex_status ON wechat_conversation_exception(status);
CREATE INDEX IF NOT EXISTS idx_conv_ex_created ON wechat_conversation_exception(created_at DESC);

COMMENT ON TABLE wechat_conversation_exception IS '微信对话异常记录表';
COMMENT ON COLUMN wechat_conversation_exception.exception_type IS '异常类型：1-消息发送失败，2-超时，3-系统错误，4-用户投诉';
COMMENT ON COLUMN wechat_conversation_exception.level IS '严重等级：1-低，2-中，3-高';
COMMENT ON COLUMN wechat_conversation_exception.status IS '处理状态：0-待处理，1-处理中，2-已解决，3-已忽略';
COMMENT ON COLUMN wechat_conversation_exception.handler_id IS '处理人ID';

-- ============================================================
-- 第21步: 创建群发消息记录表 (wechat_mass_send_record)
-- 用途: 存储群发消息的发送记录
-- ORM模型: models/mass_send.go -> MassSendRecord
-- 说明: 群发支持按标签筛选/全部用户发送，状态跟踪发送全过程
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_mass_send_record (
    id              BIGSERIAL PRIMARY KEY,
    msg_type        VARCHAR(20)   NOT NULL,
    content         TEXT           DEFAULT '',
    media_id        VARCHAR(100)   DEFAULT '',
    title           VARCHAR(200)   DEFAULT '',
    description     VARCHAR(500)   DEFAULT '',
    thumb_media_id  VARCHAR(100)   DEFAULT '',
    filter_tag_id   BIGINT         DEFAULT 0,
    filter_tag_name VARCHAR(100)   DEFAULT '',
    send_to_all     BOOLEAN        DEFAULT FALSE,
    send_count      BIGINT         DEFAULT 0,
    filter_count    BIGINT         DEFAULT 0,
    error_count     BIGINT         DEFAULT 0,
    total_count     BIGINT         DEFAULT 0,
    msg_id          VARCHAR(100)   DEFAULT '',
    msg_data_id     VARCHAR(50)    DEFAULT '',
    status          SMALLINT       DEFAULT 0 CHECK (status IN (0, 1, 2, 3, 4)),
    error_msg       VARCHAR(500)   DEFAULT '',
    scheduled_at    TIMESTAMP,
    sent_at         TIMESTAMP,
    appid           VARCHAR(32)    NOT NULL,
    created_at      TIMESTAMP      DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP      DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_mass_status ON wechat_mass_send_record(status);
CREATE INDEX IF NOT EXISTS idx_mass_appid ON wechat_mass_send_record(appid);
CREATE INDEX IF NOT EXISTS idx_mass_created ON wechat_mass_send_record(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_mass_scheduled ON wechat_mass_send_record(scheduled_at);

COMMENT ON TABLE wechat_mass_send_record IS '群发消息记录表';
COMMENT ON COLUMN wechat_mass_send_record.msg_type IS '消息类型：text/news/image/voice/video';
COMMENT ON COLUMN wechat_mass_send_record.content IS '消息内容（文本内容或素材ID）';
COMMENT ON COLUMN wechat_mass_send_record.media_id IS '素材ID（图文/图片/语音/视频）';
COMMENT ON COLUMN wechat_mass_send_record.filter_tag_id IS '筛选标签ID（0表示全部用户）';
COMMENT ON COLUMN wechat_mass_send_record.send_to_all IS '是否发送给全部用户';
COMMENT ON COLUMN wechat_mass_send_record.send_count IS '发送成功数量';
COMMENT ON COLUMN wechat_mass_send_record.status IS '状态：0-待发送，1-发送中，2-已发送，3-发送失败，4-已撤回';
COMMENT ON COLUMN wechat_mass_send_record.appid IS '公众号AppID';

-- ============================================================
-- 第22步: 创建微信支付订单表 (wechat_pay_order)
-- 用途: 存储微信支付订单记录
-- ORM模型: models/wechat_pay_order.go -> WechatPayOrder
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_pay_order (
    id              BIGSERIAL PRIMARY KEY,
    out_trade_no    VARCHAR(64)   NOT NULL,
    transaction_id  VARCHAR(64)   DEFAULT '',
    openid          VARCHAR(64)   NOT NULL,
    appid           VARCHAR(32)   NOT NULL,
    mch_id          VARCHAR(32)   NOT NULL,
    total_fee       INT           DEFAULT 0,
    fee_type        VARCHAR(10)   DEFAULT 'CNY',
    body            VARCHAR(200)  DEFAULT '',
    status          VARCHAR(20)   DEFAULT 'NOTPAY',
    trade_type      VARCHAR(20)   DEFAULT '',
    prepay_id       VARCHAR(100)  DEFAULT '',
    code_url        VARCHAR(200)  DEFAULT '',
    notify_data     TEXT,
    paid_at         TIMESTAMP,
    created_at      TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_pay_order_out_trade_no UNIQUE (out_trade_no)
);

CREATE INDEX IF NOT EXISTS idx_pay_order_transaction ON wechat_pay_order(transaction_id);
CREATE INDEX IF NOT EXISTS idx_pay_order_openid ON wechat_pay_order(openid);
CREATE INDEX IF NOT EXISTS idx_pay_order_status ON wechat_pay_order(status);
CREATE INDEX IF NOT EXISTS idx_pay_order_created ON wechat_pay_order(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pay_order_openid_status ON wechat_pay_order(openid, status);

COMMENT ON TABLE wechat_pay_order IS '微信支付订单表';
COMMENT ON COLUMN wechat_pay_order.out_trade_no IS '商户订单号（唯一）';
COMMENT ON COLUMN wechat_pay_order.transaction_id IS '微信支付订单号';
COMMENT ON COLUMN wechat_pay_order.total_fee IS '金额（分）';
COMMENT ON COLUMN wechat_pay_order.fee_type IS '货币类型（CNY）';
COMMENT ON COLUMN wechat_pay_order.status IS '订单状态：NOTPAY/SUCCESS/REFUND/CLOSED';
COMMENT ON COLUMN wechat_pay_order.trade_type IS '交易类型：JSAPI/NATIVE/APP';
COMMENT ON COLUMN wechat_pay_order.notify_data IS '微信回调通知原始数据（JSON）';
COMMENT ON COLUMN wechat_pay_order.paid_at IS '支付完成时间';

-- ============================================================
-- 第23步: 创建微信支付分账记录表 (wechat_pay_profit_sharing)
-- 用途: 存储微信支付分账记录
-- ORM模型: models/wechat_pay_profit_sharing.go -> WechatPayProfitSharing
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_pay_profit_sharing (
    id              BIGSERIAL PRIMARY KEY,
    transaction_id  VARCHAR(64)   NOT NULL,
    out_order_no    VARCHAR(64)   NOT NULL,
    order_id        VARCHAR(64)   DEFAULT '',
    appid           VARCHAR(32)   NOT NULL,
    mch_id          VARCHAR(32)   NOT NULL,
    amount          INT           DEFAULT 0,
    description     VARCHAR(200)  DEFAULT '',
    status          VARCHAR(20)   DEFAULT 'PROCESSING',
    receivers       TEXT,
    created_at      TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_profit_sharing_out_order UNIQUE (out_order_no)
);

CREATE INDEX IF NOT EXISTS idx_profit_sharing_transaction ON wechat_pay_profit_sharing(transaction_id);
CREATE INDEX IF NOT EXISTS idx_profit_sharing_status ON wechat_pay_profit_sharing(status);
CREATE INDEX IF NOT EXISTS idx_profit_sharing_created ON wechat_pay_profit_sharing(created_at DESC);

COMMENT ON TABLE wechat_pay_profit_sharing IS '微信支付分账记录表';
COMMENT ON COLUMN wechat_pay_profit_sharing.transaction_id IS '微信订单号';
COMMENT ON COLUMN wechat_pay_profit_sharing.out_order_no IS '商户分账单号（唯一）';
COMMENT ON COLUMN wechat_pay_profit_sharing.order_id IS '微信分账单号';
COMMENT ON COLUMN wechat_pay_profit_sharing.amount IS '分账金额（分）';
COMMENT ON COLUMN wechat_pay_profit_sharing.status IS '状态：PROCESSING/SUCCESS/CLOSED';
COMMENT ON COLUMN wechat_pay_profit_sharing.receivers IS '分账接收方列表（JSON）';

-- ============================================================
-- 第24步: 创建企业付款记录表 (wechat_pay_transfer)
-- 用途: 存储微信企业付款到零钱记录
-- ORM模型: models/wechat_pay_transfer.go -> WechatPayTransfer
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_pay_transfer (
    id                BIGSERIAL PRIMARY KEY,
    partner_trade_no  VARCHAR(64)   NOT NULL,
    openid            VARCHAR(64)   NOT NULL,
    appid             VARCHAR(32)   NOT NULL,
    mch_id            VARCHAR(32)   NOT NULL,
    amount            INT           DEFAULT 0,
    "desc"            VARCHAR(200)  DEFAULT '',
    spbill_create_ip  VARCHAR(32)   DEFAULT '',
    check_name        VARCHAR(20)   DEFAULT 'NO_CHECK',
    re_user_name      VARCHAR(64)   DEFAULT '',
    payment_no        VARCHAR(64)   DEFAULT '',
    status            VARCHAR(20)   DEFAULT 'SENDING',
    trade_time        VARCHAR(20)   DEFAULT '',
    created_at        TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    updated_at        TIMESTAMP     DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_transfer_partner_trade_no UNIQUE (partner_trade_no)
);

CREATE INDEX IF NOT EXISTS idx_transfer_openid ON wechat_pay_transfer(openid);
CREATE INDEX IF NOT EXISTS idx_transfer_payment_no ON wechat_pay_transfer(payment_no);
CREATE INDEX IF NOT EXISTS idx_transfer_status ON wechat_pay_transfer(status);
CREATE INDEX IF NOT EXISTS idx_transfer_created ON wechat_pay_transfer(created_at DESC);

COMMENT ON TABLE wechat_pay_transfer IS '企业付款到零钱记录表';
COMMENT ON COLUMN wechat_pay_transfer.partner_trade_no IS '商户付款单号（唯一）';
COMMENT ON COLUMN wechat_pay_transfer.amount IS '付款金额（分）';
COMMENT ON COLUMN wechat_pay_transfer."desc" IS '付款描述';
COMMENT ON COLUMN wechat_pay_transfer.check_name IS '校验方式：NO_CHECK/FORCE_CHECK';
COMMENT ON COLUMN wechat_pay_transfer.re_user_name IS '收款用户姓名';
COMMENT ON COLUMN wechat_pay_transfer.payment_no IS '微信付款单号';
COMMENT ON COLUMN wechat_pay_transfer.status IS '状态：SENDING/SENT/FAILED';

-- ============================================================
-- 第25步: 创建卡券表 (wechat_card)
-- 用途: 存储微信卡券信息
-- ORM模型: models/wechat_card.go -> WechatCard
-- ============================================================

CREATE TABLE IF NOT EXISTS wechat_card (
    id         BIGSERIAL PRIMARY KEY,
    card_id    VARCHAR(64)  NOT NULL,
    card_type  VARCHAR(32)  NOT NULL,
    card_info  TEXT         NOT NULL,
    status     VARCHAR(20)  DEFAULT '',
    created_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_card_id UNIQUE (card_id)
);

CREATE INDEX IF NOT EXISTS idx_card_type ON wechat_card(card_type);
CREATE INDEX IF NOT EXISTS idx_card_status ON wechat_card(status);
CREATE INDEX IF NOT EXISTS idx_card_created ON wechat_card(created_at DESC);

COMMENT ON TABLE wechat_card IS '微信卡券表';
COMMENT ON COLUMN wechat_card.card_id IS '卡券ID（唯一）';
COMMENT ON COLUMN wechat_card.card_type IS '卡券类型（如 GROUPON/COUPON/DISCOUNT/GIFT）';
COMMENT ON COLUMN wechat_card.card_info IS '卡券完整信息（JSON）';
COMMENT ON COLUMN wechat_card.status IS '卡券状态';

-- ============================================================
-- 第26步: 为所有含 updated_at 的表创建触发器
-- 说明: 自动更新 updated_at 字段，wechat_conversation_message / wechat_qrcode_scan_log 无此列故排除
-- ============================================================

DO $$
DECLARE
    t text;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'users',
        'roles',
        'permissions',
        'role_permissions',
        'user_roles',
        'wechat_user_info',
        'wechat_user_tags',
        'wechat_user_tag_relations',
        'wechat_user_stat_daily',
        'wechat_message',
        'wechat_reply_message',
        'wechat_template_message',
        'wechat_template',
        'wechat_menu',
        'wechat_material',
        'wechat_keyword_reply',
        'wechat_qrcode',
        'wechat_qrcode_scan_log',
        'wechat_oauth_state',
        'wechat_server_ip',
        'wechat_user_location',
        'wechat_conversation_session',
        'wechat_conversation_message',
        'wechat_conversation_exception',
        'wechat_mass_send_record',
        'wechat_pay_order',
        'wechat_pay_profit_sharing',
        'wechat_pay_transfer',
        'wechat_card'
    ]
    LOOP
        EXECUTE format('
            DROP TRIGGER IF EXISTS trigger_update_%I ON %I;
            CREATE TRIGGER trigger_update_%I
            BEFORE UPDATE ON %I
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
        ', t, t, t, t);
    END LOOP;
END;
$$;

-- ============================================================
-- 第27步: 插入初始数据
-- 说明: 所有 INSERT 均保证幂等性，重复执行不会产生重复数据
-- ============================================================

-- 插入系统内置角色（ON CONFLICT 保证幂等）
INSERT INTO roles (name, display_name, description, is_system, priority, status)
VALUES
    ('super_admin', '超级管理员', '拥有系统所有权限', TRUE, 100, 1),
    ('admin', '管理员', '拥有大部分管理权限', TRUE, 80, 1),
    ('operator', '运营人员', '负责日常运营操作', TRUE, 60, 1),
    ('viewer', '访客', '仅可查看数据', TRUE, 40, 1)
ON CONFLICT (name) DO NOTHING;

-- 为 admin 用户分配超级管理员角色（幂等，通过子查询获取真实 ID，避免硬编码 role_id=1）
INSERT INTO user_roles (user_id, role_id, created_by)
SELECT u.id, r.id, u.id
FROM users u
CROSS JOIN roles r
WHERE u.username = 'admin' AND r.name = 'super_admin'
  AND NOT EXISTS (
      SELECT 1 FROM user_roles ur
      WHERE ur.user_id = u.id AND ur.role_id = r.id
  );

-- 插入权限点（按模块分组，ON CONFLICT 保证幂等）
INSERT INTO permissions (code, name, module, action, description, parent_id, sort_order, is_system)
VALUES
    -- 系统管理模块
    ('dashboard:read', '查看仪表盘', 'dashboard', 'read', '查看数据统计仪表盘', 0, 1, TRUE),
    ('system_user:read', '查看用户', 'system_user', 'read', '查看系统用户列表', 0, 10, TRUE),
    ('system_user:write', '管理用户', 'system_user', 'write', '创建/编辑/删除系统用户', 0, 11, TRUE),
    ('system_role:read', '查看角色', 'system_role', 'read', '查看角色列表', 0, 20, TRUE),
    ('system_role:write', '管理角色', 'system_role', 'write', '创建/编辑/删除角色及权限分配', 0, 21, TRUE),
    ('system_settings:read', '查看设置', 'system_settings', 'read', '查看系统配置', 0, 30, TRUE),
    ('system_settings:write', '修改设置', 'system_settings', 'write', '修改系统配置', 0, 31, TRUE),
    -- 微信用户管理模块
    ('wechat_user:read', '查看粉丝', 'wechat_user', 'read', '查看粉丝列表和详情', 0, 40, TRUE),
    ('wechat_user:write', '管理粉丝', 'wechat_user', 'write', '编辑粉丝备注、同步用户信息', 0, 41, TRUE),
    ('wechat_user:delete', '删除粉丝', 'wechat_user', 'delete', '删除粉丝记录', 0, 42, TRUE),
    ('tag:read', '查看标签', 'tag', 'read', '查看用户标签列表', 0, 50, TRUE),
    ('tag:write', '管理标签', 'tag', 'write', '创建/编辑/删除用户标签', 0, 51, TRUE),
    -- 内容管理模块
    ('menu:read', '查看菜单', 'menu', 'read', '查看自定义菜单配置', 0, 60, TRUE),
    ('menu:write', '管理菜单', 'menu', 'write', '创建/发布/删除自定义菜单', 0, 61, TRUE),
    ('keyword:read', '查看关键词', 'keyword', 'read', '查看关键词回复规则', 0, 70, TRUE),
    ('keyword:write', '管理关键词', 'keyword', 'write', '创建/编辑/删除关键词回复规则', 0, 71, TRUE),
    ('media:read', '查看素材', 'media', 'read', '查看素材库列表', 0, 80, TRUE),
    ('media:write', '管理素材', 'media', 'write', '上传/删除素材', 0, 81, TRUE),
    ('template:read', '查看模板', 'template', 'read', '查看模板消息列表', 0, 90, TRUE),
    ('template:write', '管理模板', 'template', 'write', '添加/删除模板消息', 0, 91, TRUE),
    ('qrcode:read', '查看二维码', 'qrcode', 'read', '查看二维码列表', 0, 100, TRUE),
    ('qrcode:write', '管理二维码', 'qrcode', 'write', '创建/删除二维码', 0, 101, TRUE),
    ('mass:read', '查看群发', 'mass', 'read', '查看群发记录', 0, 110, TRUE),
    ('mass:write', '管理群发', 'mass', 'write', '创建/删除群发任务', 0, 111, TRUE),
    -- 高级功能模块
    ('oauth:read', '查看网页授权', 'oauth', 'read', '查看网页授权配置', 0, 120, TRUE),
    ('oauth:write', '管理网页授权', 'oauth', 'write', '配置网页授权', 0, 121, TRUE),
    ('card:read', '查看卡券', 'card', 'read', '查看卡券列表', 0, 130, TRUE),
    ('card:write', '管理卡券', 'card', 'write', '创建/发放卡券', 0, 131, TRUE),
    ('pay:read', '查看支付', 'pay', 'read', '查看支付订单', 0, 140, TRUE),
    ('pay:write', '管理支付', 'pay', 'write', '发起退款、分账等支付操作', 0, 141, TRUE),
    ('jssdk:read', '查看JSSDK', 'jssdk', 'read', '查看JS-SDK配置', 0, 150, TRUE),
    ('jssdk:write', '管理JSSDK', 'jssdk', 'write', '获取JS-SDK签名', 0, 151, TRUE),
    ('location:read', '查看位置', 'location', 'read', '查看用户地理位置', 0, 170, TRUE),
    ('location:write', '管理位置', 'location', 'write', '导出用户位置数据', 0, 171, TRUE),
    ('server_ip:read', '查看服务器IP', 'server_ip', 'read', '查看微信服务器IP白名单', 0, 180, TRUE),
    ('server_ip:write', '管理服务器IP', 'server_ip', 'write', '管理微信服务器IP白名单', 0, 181, TRUE),
    -- 客服会话模块
    ('conversation:read', '查看会话', 'conversation', 'read', '查看客服会话列表和详情', 0, 190, TRUE),
    ('conversation:write', '管理会话', 'conversation', 'write', '回复用户、关闭会话、转接客服', 0, 191, TRUE),
    ('conversation:delete', '删除会话', 'conversation', 'delete', '删除会话记录', 0, 192, TRUE),
    -- 统计模块
    ('stats:read', '查看统计', 'stats', 'read', '查看数据统计分析', 0, 200, TRUE),
    ('stats:write', '管理统计', 'stats', 'write', '管理统计报表和导出', 0, 201, TRUE)
ON CONFLICT (code) DO NOTHING;

-- 为超级管理员分配所有权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'super_admin'
  AND NOT EXISTS (
      SELECT 1 FROM role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );

-- 为管理员分配核心管理权限（排除 system_role:write, system_settings:write）
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'admin'
  AND p.code NOT IN ('system_role:write', 'system_settings:write')
  AND NOT EXISTS (
      SELECT 1 FROM role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );

-- 为运营人员分配日常运营权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'operator'
  AND p.code IN (
      'dashboard:read',
      'system_user:read',
      'wechat_user:read', 'wechat_user:write',
      'tag:read', 'tag:write',
      'menu:read', 'menu:write',
      'keyword:read', 'keyword:write',
      'media:read', 'media:write',
      'template:read', 'template:write',
      'qrcode:read', 'qrcode:write',
      'mass:read', 'mass:write',
      'oauth:read', 'oauth:write',
      'location:read', 'location:write',
      'conversation:read', 'conversation:write',
      'stats:read'
  )
  AND NOT EXISTS (
      SELECT 1 FROM role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );

-- 为访客分配只读权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'viewer'
  AND p.code IN (
      'dashboard:read',
      'system_user:read',
      'wechat_user:read',
      'tag:read',
      'menu:read',
      'keyword:read',
      'media:read',
      'template:read',
      'qrcode:read',
      'mass:read',
      'oauth:read',
      'card:read',
      'pay:read',
      'jssdk:read',
      'location:read',
      'server_ip:read',
      'conversation:read',
      'stats:read'
  )
  AND NOT EXISTS (
      SELECT 1 FROM role_permissions rp
      WHERE rp.role_id = r.id AND rp.permission_id = p.id
  );

-- 示例关键词回复由 internal/wechat/keyword/service.go InitDefaultKeywords 提供

-- ============================================================
-- 提交事务
-- 说明: 所有 DDL + DML 成功则提交，失败则自动回滚
-- ============================================================

COMMIT;

-- ============================================================
-- 以下为验证脚本（在事务外执行，不影响上述操作）
-- ============================================================

-- 验证表创建结果
SELECT
    tablename AS "表名",
    pg_size_pretty(pg_total_relation_size(quote_ident(tablename))) AS "表大小"
FROM pg_tables
WHERE schemaname = 'public'
    AND tablename IN (
        'users',
        'roles',
        'permissions',
        'role_permissions',
        'user_roles',
        'route_permissions',
        'wechat_user_info',
        'wechat_user_tags',
        'wechat_user_tag_relations',
        'wechat_user_stat_daily',
        'wechat_message',
        'wechat_reply_message',
        'wechat_template_message',
        'wechat_template',
        'wechat_menu',
        'wechat_material',
        'wechat_keyword_reply',
        'wechat_qrcode',
        'wechat_qrcode_scan_log',
        'wechat_oauth_state',
        'wechat_server_ip',
        'wechat_user_location',
        'wechat_conversation_session',
        'wechat_conversation_message',
        'wechat_conversation_exception',
        'wechat_mass_send_record',
        'wechat_pay_order',
        'wechat_pay_profit_sharing',
        'wechat_pay_transfer',
        'wechat_card'
    )
ORDER BY tablename;

-- ============================================================
--       现统一为 id BIGSERIAL 主键 + user_id 外键引用，与 Go ORM 模型保持一致。
-- 注意：本迁移幂等，可重复执行不会报错。
-- ============================================================

DO $$
BEGIN
    -- 1. wechat_user_info: 添加 id 列并重建主键
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'wechat_user_info' AND column_name = 'id'
    ) THEN
        -- 添加 id 列（自动填充已有数据的序列值）
        ALTER TABLE wechat_user_info ADD COLUMN id BIGSERIAL;
        -- 将主键从 (openid) 改为 (id)
        ALTER TABLE wechat_user_info DROP CONSTRAINT IF EXISTS wechat_user_info_pkey;
        ALTER TABLE wechat_user_info ADD PRIMARY KEY (id);
        -- openid 保留唯一约束
        ALTER TABLE wechat_user_info ADD CONSTRAINT uk_user_info_openid UNIQUE (openid);
    END IF;

    -- 2. wechat_user_tag_relation: 将 openid 列改为 user_id
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'wechat_user_tag_relation' AND column_name = 'openid'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'wechat_user_tag_relation' AND column_name = 'user_id'
    ) THEN
        -- 数据迁移：将 openid 转换为 wechat_user_info.id 后填入 user_id
        ALTER TABLE wechat_user_tag_relation ADD COLUMN user_id BIGINT;
        UPDATE wechat_user_tag_relation r
            SET user_id = u.id
            FROM wechat_user_info u
            WHERE r.openid = u.openid;
        -- 无法匹配的数据（对应用户不存在）设为 NULL
        -- 删除 openid 列及旧约束
        ALTER TABLE wechat_user_tag_relation DROP CONSTRAINT IF EXISTS uk_user_tag_rel;
        ALTER TABLE wechat_user_tag_relation DROP COLUMN openid;
        -- 重建约束和索引
        ALTER TABLE wechat_user_tag_relation ADD CONSTRAINT uk_user_tag_rel UNIQUE (user_id, tag_id);
        DROP INDEX IF EXISTS idx_user_tag_rel_openid;
        CREATE INDEX IF NOT EXISTS idx_user_tag_rel_user_id ON wechat_user_tag_relation(user_id);
    END IF;
END $$;

-- ============================================================
-- 数据库迁移：表名统一为复数形式
-- 说明：早期 SQL 中标签表/关联表使用单数名称（wechat_user_tag / wechat_user_tag_relation），
--       Go ORM 模型声明为复数形式（wechat_user_tags / wechat_user_tag_relations），
--       本迁移将旧表重命名为与模型一致的新名称。
-- 注意：本迁移幂等，可重复执行不会报错。
-- ============================================================

DO $$
BEGIN
    -- 1. 标签表 wechat_user_tag → wechat_user_tags
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'wechat_user_tag')
       AND NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'wechat_user_tags') THEN
        ALTER TABLE wechat_user_tag RENAME TO wechat_user_tags;
        ALTER INDEX IF EXISTS idx_user_tag_name RENAME TO idx_user_tags_name;
    END IF;

    -- 2. 关联表 wechat_user_tag_relation → wechat_user_tag_relations
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'wechat_user_tag_relation')
       AND NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'wechat_user_tag_relations') THEN
        ALTER TABLE wechat_user_tag_relation RENAME TO wechat_user_tag_relations;
        ALTER INDEX IF EXISTS idx_user_tag_rel_user_id RENAME TO idx_user_tag_rel_user_id;
        ALTER INDEX IF EXISTS idx_user_tag_rel_tag RENAME TO idx_user_tag_rel_tag;
    END IF;
END $$;

-- ============================================================
-- 数据库迁移：wechat_user_tags 表添加 tag_id 列
-- 说明：早期建表遗漏了 tag_id 列（Go 模型 WechatUserTag 需要此列存储微信标签ID），
--       本迁移为已有表补充该列。
-- 注意：本迁移幂等，可重复执行不会报错。
-- ============================================================

DO $$
BEGIN
    -- 为 wechat_user_tags 补充 tag_id 列
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_name = 'wechat_user_tags' AND column_name = 'tag_id') THEN
        ALTER TABLE wechat_user_tags ADD COLUMN tag_id BIGINT;
        -- 用 id 填充已有数据的 tag_id（微信标签ID原存储在主键 id 中）
        UPDATE wechat_user_tags SET tag_id = id WHERE tag_id IS NULL;
        ALTER TABLE wechat_user_tags ALTER COLUMN tag_id SET NOT NULL;
        CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tags_tag_id ON wechat_user_tags(tag_id);
    END IF;
END $$;
