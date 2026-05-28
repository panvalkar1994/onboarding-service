package authredirect

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrInvalidRedirectURI = errors.New("redirect_uri is not allowed")

// Validate checks redirect_uri is an absolute http(s) URL whose host is allowed.
func Validate(redirectURI string, allowedHosts []string) (*url.URL, error) {
	if redirectURI == "" {
		return nil, nil
	}

	u, err := url.Parse(redirectURI)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%w: malformed URL", ErrInvalidRedirectURI)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("%w: only http and https are allowed", ErrInvalidRedirectURI)
	}

	host := strings.ToLower(u.Hostname())
	for _, allowed := range allowedHosts {
		allowed = strings.TrimSpace(strings.ToLower(allowed))
		if allowed == "" {
			continue
		}
		if host == allowed {
			return u, nil
		}
	}

	return nil, ErrInvalidRedirectURI
}

// BuildCallback appends token and optional state to the redirect target.
func BuildCallback(target *url.URL, token, state string) string {
	if target == nil {
		return ""
	}
	q := target.Query()
	q.Set("token", token)
	if state != "" {
		q.Set("state", state)
	}
	out := *target
	out.RawQuery = q.Encode()
	return out.String()
}
