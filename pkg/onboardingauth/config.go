package onboardingauth

// Config configures Gin middleware for an app that uses onboarding-service as login UI.
type Config struct {
	// LoginURL is the onboarding login page, e.g. http://localhost:8080/login
	LoginURL string
	// JWTSecret must match onboarding-service jwt.secret.
	JWTSecret string
	// CookieName stores the session token in the browser (default: onboarding_token).
	CookieName string
	// TokenQueryKey is the query param set on redirect back (default: token).
	TokenQueryKey string
	// StateQueryKey is the CSRF state query param (default: state).
	StateQueryKey string
	// StateCookieName stores expected state during login redirect (default: onboarding_auth_state).
	StateCookieName string
	// CookieSecure sets Secure flag on auth cookie.
	CookieSecure bool
	// CookieMaxAge seconds for auth cookie (0 = session cookie).
	CookieMaxAge int
}

func (c *Config) withDefaults() Config {
	out := *c
	if out.CookieName == "" {
		out.CookieName = "onboarding_token"
	}
	if out.TokenQueryKey == "" {
		out.TokenQueryKey = "token"
	}
	if out.StateQueryKey == "" {
		out.StateQueryKey = "state"
	}
	if out.StateCookieName == "" {
		out.StateCookieName = "onboarding_auth_state"
	}
	return out
}
