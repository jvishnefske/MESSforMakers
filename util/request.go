package util

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// Redacted replaces the value of any header that can carry a credential.
const Redacted = "[redacted]"

var sensitiveHeaders = map[string]bool{
	"Authorization":       true,
	"Cookie":              true,
	"Proxy-Authorization": true,
	"Set-Cookie":          true,
	"X-Api-Key":           true,
	"X-Csrf-Token":        true,
}

// RequestSummary describes a request for debug logging: the request line and the
// headers, sorted, with credential-bearing header values redacted. The body is
// never read, so form fields such as passwords cannot reach the log.
func RequestSummary(r *http.Request) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s %s\n", r.Method, r.URL.RequestURI(), r.Proto)
	fmt.Fprintf(&b, "Host: %q\n", r.Host)

	names := make([]string, 0, len(r.Header))
	for name := range r.Header {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		canonical := http.CanonicalHeaderKey(name)
		for _, v := range r.Header[name] {
			if sensitiveHeaders[canonical] {
				v = Redacted
			}
			fmt.Fprintf(&b, "%s: %q\n", logSafeName(canonical), v)
		}
	}
	return b.String()
}

// logSafeName returns a header name as is when it is a valid HTTP token, and
// quoted otherwise, so a crafted name cannot start a new log line.
func logSafeName(name string) string {
	if name == "" {
		return `""`
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isToken := c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0
		if !isToken {
			return strconv.Quote(name)
		}
	}
	return name
}
