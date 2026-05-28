package models

import "time"

type User struct {
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Role struct {
	RoleID      int64  `json:"role_id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Permission struct {
	PermissionID int64  `json:"permission_id"`
	Entity       string `json:"entity"`
	Action       string `json:"action"`
}

type RoleProfile struct {
	User        User         `json:"user"`
	Roles       []Role       `json:"roles"`
	Permissions []Permission `json:"permissions"`
}

type UserWithRoles struct {
	User  User   `json:"user"`
	Roles []Role `json:"roles"`
}

const (
	ActionRead   = "read"
	ActionWrite  = "write"
	ActionUpdate = "update"
	ActionDelete = "delete"

	RoleAdmin = "admin"
	RoleUser  = "user"
)
