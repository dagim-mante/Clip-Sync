package session

import (
	"net"
	"net/url"
	"strings"
)

// InvalidServerURLError carries a message that is safe to show to the user.
type InvalidServerURLError struct{ Reason string }

func (e *InvalidServerURLError) Error() string { return "invalid server address: " + e.Reason }

// NormalizeServerURL turns what the user typed into a clean base URL.
//
//	"localhost:8080"        -> "http://localhost:8080"
//	"clips.example.com/"    -> "https://clips.example.com"
//	"http://clips.example"  -> error: plain http is only allowed for localhost
func NormalizeServerURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", &InvalidServerURLError{"Enter the server address."}
	}

	if !strings.Contains(raw, "://") {
		if isLoopbackHost(hostOf(raw)) {
			raw = "http://" + raw
		} else {
			raw = "https://" + raw
		}
	}

	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "", &InvalidServerURLError{"That doesn’t look like a valid address."}
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", &InvalidServerURLError{"Start the address with https://"}
	}
	if u.User != nil {
		return "", &InvalidServerURLError{"Remove the username and password from the address."}
	}
	if u.Scheme == "http" && !isLoopbackHost(u.Hostname()) {
		return "", &InvalidServerURLError{"Use https://. Plain http:// is only allowed for localhost."}
	}

	u.RawQuery, u.Fragment, u.RawFragment = "", "", ""
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), ""
	return u.String(), nil
}

// hostOf extracts the host from a scheme-less address like "localhost:8080/x".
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
