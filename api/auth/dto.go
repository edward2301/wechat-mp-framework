package auth

// ============================================================
// 用户认证 DTO
// 位置：业务DTO放在 api/{module}/dto.go
// ============================================================

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username          string `json:"username" valid:"Required;MinSize(3);MaxSize(50)"`
	Password          string `json:"password" valid:"Required;MinSize(6);MaxSize(100)"`
	Email             string `json:"email" valid:"Email"`
	Nickname          string `json:"nickname" valid:"MaxSize(100)"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username          string `json:"username" valid:"Required"`
	Password          string `json:"password" valid:"Required"`
	DeviceFingerprint string `json:"device_fingerprint"`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" valid:"Required"`
	NewPassword string `json:"new_password" valid:"Required;MinSize(6)"`
}

// UpdateProfileRequest 更新资料请求
type UpdateProfileRequest struct {
	Nickname string `json:"nickname" valid:"MaxSize(100)"`
	Email    string `json:"email" valid:"Email"`
	Avatar   string `json:"avatar"`
}

// UserResponse 用户信息响应
type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Avatar   string `json:"avatar"`
	Status   int    `json:"status"`
}

// SessionResponse 会话信息响应
type SessionResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
	Device    string `json:"device"`
	IP        string `json:"ip"`
}

// ProfileUpdateResponse 更新资料响应
type ProfileUpdateResponse struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}
