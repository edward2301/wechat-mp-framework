// user_handler.go - 管理员用户管理控制器
package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/beego/beego/v2/client/orm"

	"wechat-beego-framework/api/common"
	"wechat-beego-framework/models"
	"wechat-beego-framework/pkg/jwt"
	"wechat-beego-framework/pkg/log"
	"wechat-beego-framework/services/database"
)

// UserHandler 管理员用户管理控制器
type UserHandler struct {
	common.BaseHandler
}

// SuperAdminUsername 超级管理员用户名
const SuperAdminUsername = "admin"

// SuperAdminRole 超级管理员角色标识
const SuperAdminRole = "super_admin"

// NewUserHandler 创建用户管理处理器
func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser() {
	var req UserCreateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	o := database.GetORM()
	existing := &models.User{Username: req.Username}
	if o.Read(existing, "Username") == nil {
		h.Fail(400, "username already exists")
		return
	}

	// 超级管理员角色唯一性检查：不可创建新的 super_admin 用户
	if req.Role == SuperAdminRole {
		existsCount, _ := o.QueryTable(&models.User{}).Filter("Role", SuperAdminRole).Count()
		if existsCount > 0 {
			h.Fail(403, "超级管理员角色已存在，不可重复创建")
			return
		}
	}

	salt := generateSalt()
	password := hashPassword(req.Password, salt)

	user := &models.User{
		Username: req.Username,
		Password: password,
		Salt:     salt,
		Email:    req.Email,
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
		Role:     req.Role,
		Status:   1,
	}

	if o != nil {
		_, err := o.Insert(user)
		if err != nil {
			h.Fail(500, "failed to create user: "+err.Error())
			return
		}
	}

	log.Info("User created: %s", req.Username)
	h.Success(user)
}

// GetUser 获取用户详情
func (h *UserHandler) GetUser() {
	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "user id is required")
		return
	}

	o := database.GetORM()
	user := &models.User{}
	user.BaseModel.ID = id
	if err := o.Read(user); err != nil {
		h.Fail(404, "user not found")
		return
	}

	user.Password = ""
	h.Success(UserDetailResponse{
		User:         user,
		IsSuperAdmin: user.Username == SuperAdminUsername,
	})
}

// ListUsers 获取用户列表
func (h *UserHandler) ListUsers() {
	page, _ := h.GetInt("page", 1)
	pageSize, _ := h.GetInt("page_size", 20)
	status := h.GetString("status")
	keyword := h.GetString("keyword")

	o := database.GetORM()
	qs := o.QueryTable(&models.User{})

	// 构建查询条件
	cond := orm.NewCondition()

	// 状态筛选
	if status != "" {
		if s, err := strconv.Atoi(status); err == nil {
			cond = cond.And("Status", s)
		} else if status == "active" || status == "1" {
			cond = cond.And("Status", 1)
		} else if status == "disabled" || status == "0" {
			cond = cond.And("Status", 0)
		}
	}

	// 关键词搜索（用户名、昵称、邮箱 OR 条件）
	if keyword != "" {
		keywordCond := orm.NewCondition().
			Or("Username__icontains", keyword).
			Or("Nickname__icontains", keyword).
			Or("Email__icontains", keyword)
		cond = cond.AndCond(keywordCond)
	}

	qs = qs.SetCond(cond)

	total, _ := qs.Count()

	var users []models.User
	_, err := qs.OrderBy("-Id").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(&users)

	if err != nil {
		h.Fail(500, "failed to get users: "+err.Error())
		return
	}

	for i := range users {
		users[i].Password = ""
	}

	h.Success(UserListResponse{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Data:     users,
	})
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser() {
	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "user id is required")
		return
	}

	var req UserUpdateRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	o := database.GetORM()
	user := &models.User{}
	user.BaseModel.ID = id
	if err := o.Read(user); err != nil {
		h.Fail(404, "user not found")
		return
	}

	// 超级管理员保护：不可修改 username, role, status
	if user.Username == SuperAdminUsername {
		// 检查是否有非法修改请求
		if req.Status > 0 && int8(req.Status) != user.Status {
			h.Fail(403, "超级管理员不可修改启用状态")
			return
		}
		if req.Role != "" && req.Role != user.Role {
			h.Fail(403, "超级管理员不可修改角色")
			return
		}
		// 允许修改的字段：Email, Avatar, Nickname
		if req.Email != "" {
			user.Email = req.Email
		}
		if req.Avatar != "" {
			user.Avatar = req.Avatar
		}
		if req.Nickname != "" {
			user.Nickname = req.Nickname
		}
	} else {
		if req.Email != "" {
			user.Email = req.Email
		}
		if req.Nickname != "" {
			user.Nickname = req.Nickname
		}
		if req.Avatar != "" {
			user.Avatar = req.Avatar
		}
		if req.Status > 0 {
			user.Status = int8(req.Status)
		}
		if req.Role != "" {
			// 超级管理员角色唯一性检查：不可将 super_admin 角色分配给其他用户
			if req.Role == SuperAdminRole && user.Role != SuperAdminRole {
				existsCount, _ := o.QueryTable(&models.User{}).Filter("Role", SuperAdminRole).Count()
				if existsCount > 0 {
					h.Fail(403, "超级管理员角色已存在，不可重复分配")
					return
				}
			}
			user.Role = req.Role
		}
	}

	if _, err := o.Update(user); err != nil {
		h.Fail(500, "failed to update user: "+err.Error())
		return
	}

	user.Password = ""
	h.Success(user)
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser() {
	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "user id is required")
		return
	}

	o := database.GetORM()
	user := &models.User{}
	user.BaseModel.ID = id
	if err := o.Read(user); err != nil {
		h.Fail(404, "user not found")
		return
	}

	// 超级管理员保护：不可删除
	if user.Username == SuperAdminUsername {
		h.Fail(403, "超级管理员不可删除")
		return
	}

	if h.getUserIDFromToken() == id {
		h.Fail(400, "cannot delete yourself")
		return
	}

	if _, err := o.Delete(user); err != nil {
		h.Fail(500, "failed to delete user: "+err.Error())
		return
	}

	h.SuccessMsg("user deleted successfully")
}

// ChangeUserPassword 修改用户密码
func (h *UserHandler) ChangeUserPassword() {
	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(400, "user id is required")
		return
	}

	var req PasswordChangeRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(400, "invalid request")
		return
	}

	o := database.GetORM()
	user := &models.User{}
	user.BaseModel.ID = id
	if err := o.Read(user); err != nil {
		h.Fail(404, "user not found")
		return
	}

	if h.getUserIDFromToken() == id {
		if req.OldPassword == "" {
			h.Fail(400, "old password is required")
			return
		}
		oldHash := hashPassword(req.OldPassword, user.Salt)
		if oldHash != user.Password {
			h.Fail(400, "old password is incorrect")
			return
		}
	}

	newSalt := generateSalt()
	newPassword := hashPassword(req.NewPassword, newSalt)

	user.Salt = newSalt
	user.Password = newPassword

	if _, err := o.Update(user, "Salt", "Password"); err != nil {
		h.Fail(500, "failed to change password: "+err.Error())
		return
	}

	h.SuccessMsg("password changed successfully")
}

// AssignUserRole 分配用户角色
func (h *UserHandler) AssignUserRole() {
	idStr := h.GetString(":id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	if id == 0 {
		h.Fail(http.StatusBadRequest, "user id is required")
		return
	}

	var req AssignRoleRequest
	if err := h.ParseJSON(&req); err != nil {
		h.Fail(http.StatusBadRequest, "invalid request")
		return
	}

	o := database.GetORM()
	u := &models.User{}
	u.BaseModel.ID = id
	if err := o.Read(u); err != nil {
		h.Fail(http.StatusNotFound, "user not found")
		return
	}

	// 超级管理员保护：不可修改角色
	if u.Username == SuperAdminUsername {
		h.Fail(http.StatusForbidden, "超级管理员不可修改角色")
		return
	}

	// 超级管理员角色唯一性检查：不可将 super_admin 角色分配给其他用户
	if req.Role == SuperAdminRole {
		// 检查是否已存在其他 super_admin 用户
		existsCount, _ := o.QueryTable(&models.User{}).Filter("Role", SuperAdminRole).Exclude("id", id).Count()
		if existsCount > 0 {
			h.Fail(http.StatusForbidden, "超级管理员角色已存在，不可重复分配")
			return
		}
	}

	u.Role = req.Role

	if _, err := o.Update(u, "Role"); err != nil {
		h.Fail(http.StatusInternalServerError, "failed to assign role: "+err.Error())
		return
	}

	h.SuccessMsg("role assigned successfully")
}

// GetUserStats 获取用户统计
func (h *UserHandler) GetUserStats() {
	o := database.GetORM()

	total, _ := o.QueryTable(&models.User{}).Count()
	active, _ := o.QueryTable(&models.User{}).Filter("Status", 1).Count()
	disabled, _ := o.QueryTable(&models.User{}).Filter("Status", 0).Count()

	wxTotal, _ := o.QueryTable(new(models.WechatUserInfo)).Count()
	wxActive, _ := o.QueryTable(new(models.WechatUserInfo)).Filter("subscribe_status", 1).Count()

	h.Success(UserStatsResponse{
		TotalUsers:    total,
		ActiveUsers:   active,
		DisabledUsers: disabled,
		WechatUsers: WechatUserStats{
			Total:        int(wxTotal),
			Subscribed:   int(wxActive),
			Unsubscribed: int(wxTotal - wxActive),
		},
	})
}

// getUserIDFromToken 从 Token 获取用户 ID
func (h *UserHandler) getUserIDFromToken() int64 {
	token := h.ExtractBearerToken()
	if token == "" {
		return 0
	}

	claims, err := jwt.ValidateToken(token)
	if err != nil {
		return 0
	}

	if !database.IsDatabaseEnabled() {
		return 0
	}

	o := database.GetORM()
	var u models.User
	if err := o.QueryTable(&models.User{}).Filter("username", claims.Username).One(&u); err != nil {
		return 0
	}
	return u.ID
}

// generateSalt 生成随机盐值
func generateSalt() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		// 回退方案：使用时间戳
		h := sha256.New()
		h.Write([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
		return hex.EncodeToString(h.Sum(nil))[:16]
	}
	return hex.EncodeToString(bytes)[:16]
}

// hashPassword 哈希密码（加盐 SHA256）
func hashPassword(password, salt string) string {
	h := sha256.New()
	h.Write([]byte(password + salt))
	return hex.EncodeToString(h.Sum(nil))
}

// ServeAdminPage GET /admin 后台管理界面
func (h *UserHandler) ServeAdminPage() {
	h.Ctx.Output.Header("Content-Type", "text/html; charset=utf-8")
	h.Ctx.ResponseWriter.WriteHeader(http.StatusOK)
	http.ServeFile(h.Ctx.ResponseWriter, h.Ctx.Request, filepath.Join("static", "admin.html"))
}
