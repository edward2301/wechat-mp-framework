// Package models 数据模型
package models

import "time"

// BaseModel 基础模型，所有模型都应嵌入此结构
type BaseModel struct {
	ID        int64     `json:"id" orm:"column(id);auto;pk"` // 主键ID，自增
	CreatedAt time.Time `json:"created_at" orm:"column(created_at)"`
	UpdatedAt time.Time `json:"updated_at" orm:"column(updated_at)"`
}

// User 用户表
type User struct {
	BaseModel `json:",inline"`
	Username  string `json:"username" orm:"column(username);size(50);unique"` // 用户名（唯一）
	Password  string `json:"-" orm:"column(password);size(255)"`              // 密码（SHA256加盐哈希）
	Salt      string `json:"-" orm:"column(salt);size(50)"`                   // 密码盐值
	Email     string `json:"email" orm:"column(email);size(100);null"`        // 邮箱地址
	Nickname  string `json:"nickname" orm:"column(nickname);size(50);null"`   // 用户昵称
	Avatar    string `json:"avatar" orm:"column(avatar);size(500);null"`      // 头像URL
	Role      string `json:"role" orm:"column(role);size(50);null"`           // 用户角色
	Status    int8   `json:"status" orm:"column(status);default(1)"`          // 状态：0-禁用，1-启用
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}
