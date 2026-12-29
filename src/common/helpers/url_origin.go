package helpers

import (
	"net/url"
	"strings"
)

// IsSameOrigin reports whether both urls reach the same scheme, host and port; an url without a host never does.
func IsSameOrigin(first string, second string) bool {
	firstUrl, err := url.Parse(strings.TrimSpace(first))
	if err != nil || firstUrl.Hostname() == "" {
		return false
	}
	secondUrl, err := url.Parse(strings.TrimSpace(second))
	if err != nil {
		return false
	}
	return firstUrl.Scheme == secondUrl.Scheme &&
		strings.EqualFold(firstUrl.Hostname(), secondUrl.Hostname()) &&
		portOf(firstUrl) == portOf(secondUrl)
}

func portOf(target *url.URL) string {
	if port := target.Port(); port != "" {
		return port
	}
	switch target.Scheme {
	case "https":
		return "443"
	case "http":
		return "80"
	}
	return ""
}
