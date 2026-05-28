package dto

type SignupRequest struct {
	Name         string `json:"name" binding:"required,min=1,max=255"`
	Email        string `json:"email" binding:"required,email"`
	Username     string `json:"username" binding:"required,min=3,max=100,alphanum"`
	Password     string `json:"password" binding:"required,min=8,max=72"`
	RedirectURI  string `json:"redirect_uri,omitempty"`
	State        string `json:"state,omitempty"`
}

type LoginRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required"`
	RedirectURI string `json:"redirect_uri,omitempty"`
	State       string `json:"state,omitempty"`
}

type AuthResponse struct {
	Token       string       `json:"token"`
	User        UserResponse `json:"user"`
	RedirectURL string       `json:"redirect_url,omitempty"`
}

type UserResponse struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type AssignRolesRequest struct {
	RoleIDs []int64 `json:"role_ids" binding:"required,min=1,dive,gt=0"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
