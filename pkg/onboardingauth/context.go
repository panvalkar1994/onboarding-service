package onboardingauth

import "github.com/gin-gonic/gin"

type contextKey string

const claimsKey contextKey = "onboarding_auth_claims"

// ClaimsFromContext returns JWT claims set by RequireAuth middleware.
func ClaimsFromContext(c *gin.Context) (*Claims, bool) {
	v, ok := c.Get(string(claimsKey))
	if !ok {
		return nil, false
	}
	claims, ok := v.(*Claims)
	return claims, ok
}

func setClaims(c *gin.Context, claims *Claims) {
	c.Set(string(claimsKey), claims)
}
