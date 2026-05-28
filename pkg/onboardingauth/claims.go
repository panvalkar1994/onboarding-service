package onboardingauth

import "github.com/golang-jwt/jwt/v5"

// Claims matches tokens issued by onboarding-service.
type Claims struct {
	UserID   int64  `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
