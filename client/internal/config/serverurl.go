package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// ServerURL returns the server address from CLIPSYNC_SERVER_URL as a clean
// base URL. Call LoadDotEnv first so the .env file is taken into account.
//
//	"localhost:3000"       -> "http://localhost:3000"
//	"clips.example.com/"   -> "https://clips.example.com"
//	"http://clips.example" -> error: plain http is only allowed for localhost
func ServerURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv(ServerURLEnv))
	if raw == "" {
		return "", fmt.Errorf("%s is not set: add it to the .env file", ServerURLEnv)
	}
	base, err := normalizeServerURL(raw)
	if err != nil {
		return "", fmt.Errorf("%s=%q: %w", ServerURLEnv, raw, err)
	}
	return base, nil
}

func normalizeServerURL(raw string) (string, error) {
	if !strings.Contains(raw, "://") {
		if isLoopbackHost(hostOf(raw)) {
			raw = "http://" + raw
		} else {
			raw = "https://" + raw
		}
	}

	u, err := url.Parse(raw)
	switch {
	case err != nil || u.Hostname() == "":
		return "", fmt.Errorf("not a valid address")
	case u.Scheme != "http" && u.Scheme != "https":
		return "", fmt.Errorf("the address must start with https://")
	case u.User != nil:
		return "", fmt.Errorf("the address must not contain a username or password")
	case u.Scheme == "http" && !isLoopbackHost(u.Hostname()):
		return "", fmt.Errorf("plain http:// is only allowed for localhost")
	}

	u.RawQuery, u.Fragment, u.RawFragment = "", "", ""
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), ""
	return u.String(), nil
}

// hostOf extracts the host from a scheme-less address like "localhost:3000/x".
func hostOf(s string) string {
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		return h
	}
	return strings.Trim(s, "[]")
}

func isLoopbackHost(h string) bool {
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}
