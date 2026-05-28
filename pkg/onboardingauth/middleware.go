package onboardingauth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RequireAuth redirects unauthenticated browser requests to the onboarding login UI.
// API clients sending Accept: application/json receive 401 instead of a redirect.
func RequireAuth(cfg Config) gin.HandlerFunc {
	cfg = cfg.withDefaults()

	return func(c *gin.Context) {
		if cfg.LoginURL == "" || cfg.JWTSecret == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "auth middleware is not configured"})
			return
		}

		if token := c.Query(cfg.TokenQueryKey); token != "" {
			handleLoginCallback(c, cfg, token)
			return
		}

		token := tokenFromRequest(c, cfg)
		if token == "" {
			redirectToLogin(c, cfg)
			return
		}

		claims, err := parseToken(token, cfg.JWTSecret)
		if err != nil {
			clearAuthCookie(c, cfg)
			redirectToLogin(c, cfg)
			return
		}

		setClaims(c, claims)
		c.Next()
	}
}

func handleLoginCallback(c *gin.Context, cfg Config, token string) {
	if state := c.Query(cfg.StateQueryKey); state != "" {
		if cookieState, err := c.Cookie(cfg.StateCookieName); err != nil || cookieState != state {
			abortAuthError(c, http.StatusUnauthorized, "invalid auth state")
			return
		}
	}

	claims, err := parseToken(token, cfg.JWTSecret)
	if err != nil {
		abortAuthError(c, http.StatusUnauthorized, "invalid token")
		return
	}

	setAuthCookie(c, cfg, token)
	clearStateCookie(c, cfg)
	setClaims(c, claims)

	c.Redirect(http.StatusFound, cleanCallbackURL(c, cfg))
	c.Abort()
}

func tokenFromRequest(c *gin.Context, cfg Config) string {
	if h := c.GetHeader("Authorization"); h != "" {
		const prefix = "Bearer "
		if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
			return strings.TrimSpace(h[len(prefix):])
		}
	}
	if cookie, err := c.Cookie(cfg.CookieName); err == nil && cookie != "" {
		return cookie
	}
	return ""
}

func parseToken(token, secret string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return claims, nil
}

func redirectToLogin(c *gin.Context, cfg Config) {
	if wantsJSON(c) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	state, err := randomState()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create auth state"})
		return
	}

	setStateCookie(c, cfg, state)

	loginURL, err := url.Parse(cfg.LoginURL)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "invalid login url"})
		return
	}

	q := loginURL.Query()
	q.Set("redirect_uri", requestURL(c))
	q.Set("state", state)
	loginURL.RawQuery = q.Encode()

	c.Redirect(http.StatusFound, loginURL.String())
	c.Abort()
}

func requestURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if forwarded := c.GetHeader("X-Forwarded-Proto"); forwarded != "" {
		scheme = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	u := fmt.Sprintf("%s://%s%s", scheme, c.Request.Host, c.Request.URL.Path)
	if c.Request.URL.RawQuery != "" {
		u += "?" + c.Request.URL.RawQuery
	}
	return u
}

func cleanCallbackURL(c *gin.Context, cfg Config) string {
	u := *c.Request.URL
	q := u.Query()
	q.Del(cfg.TokenQueryKey)
	q.Del(cfg.StateQueryKey)
	u.RawQuery = q.Encode()
	if u.RawQuery != "" {
		return u.Path + "?" + u.RawQuery
	}
	return u.Path
}

func wantsJSON(c *gin.Context) bool {
	accept := c.GetHeader("Accept")
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func setAuthCookie(c *gin.Context, cfg Config, token string) {
	maxAge := cfg.CookieMaxAge
	if maxAge <= 0 {
		maxAge = 86400
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cfg.CookieName, token, maxAge, "/", "", cfg.CookieSecure, true)
}

func clearAuthCookie(c *gin.Context, cfg Config) {
	c.SetCookie(cfg.CookieName, "", -1, "/", "", cfg.CookieSecure, true)
}

func setStateCookie(c *gin.Context, cfg Config, state string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(cfg.StateCookieName, state, 600, "/", "", cfg.CookieSecure, true)
}

func clearStateCookie(c *gin.Context, cfg Config) {
	c.SetCookie(cfg.StateCookieName, "", -1, "/", "", cfg.CookieSecure, true)
}

func abortAuthError(c *gin.Context, code int, msg string) {
	if wantsJSON(c) {
		c.AbortWithStatusJSON(code, gin.H{"error": msg})
		return
	}
	c.AbortWithStatus(code)
}
