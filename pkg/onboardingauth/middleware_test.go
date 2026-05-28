package onboardingauth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestRequireAuthRedirectsWhenMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/dashboard", RequireAuth(Config{
		LoginURL:  "http://auth.local/login",
		JWTSecret: "test-secret",
	}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("status=%d want=%d", w.Code, http.StatusFound)
	}
	loc := w.Header().Get("Location")
	if loc == "" || !contains(loc, "redirect_uri=") || !contains(loc, "state=") {
		t.Fatalf("unexpected location: %s", loc)
	}
}

func TestRequireAuthAcceptsBearerToken(t *testing.T) {
	token := signTestToken(t, "test-secret", 42)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/dashboard", RequireAuth(Config{
		LoginURL:  "http://auth.local/login",
		JWTSecret: "test-secret",
	}), func(c *gin.Context) {
		claims, ok := ClaimsFromContext(c)
		if !ok || claims.UserID != 42 {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func signTestToken(t *testing.T, secret string, userID int64) string {
	t.Helper()
	claims := Claims{
		UserID: userID,
		Email:  "a@b.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func contains(s, part string) bool {
	return len(s) >= len(part) && (s == part || len(part) == 0 || indexOf(s, part) >= 0)
}

func indexOf(s, part string) int {
	for i := 0; i <= len(s)-len(part); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
