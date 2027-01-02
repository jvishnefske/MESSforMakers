package util

import (
	"fmt"
	"net/http"
	"sort"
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
	writeToken(&b, r.Method)
	fmt.Fprintf(&b, " %s %s\n", OneLine(r.URL.RequestURI()), OneLine(r.Proto))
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
			writeToken(&b, canonical)
			// Sprintf, not Fprintf: %q escapes line breaks in the string it returns.
			b.WriteString(fmt.Sprintf(": %q\n", v))
		}
	}
	return b.String()
}

// tokenChars are the characters of an HTTP token (RFC 9110, section 5.6.2):
// method and header names are tokens.
const tokenChars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!#$%&'*+-.^_`|~"

// logToken returns s, copied from tokenChars, when it is a non-empty HTTP
// token, and false otherwise. A token cannot start a new log line.
func logToken(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		j := strings.IndexByte(tokenChars, s[i])
		if j < 0 {
			return "", false
		}
		b.WriteByte(tokenChars[j])
	}
	return b.String(), true
}

// writeToken writes a method or header name as is when it is a valid HTTP
// token, and quoted otherwise, so a crafted name cannot start a new log line.
func writeToken(b *strings.Builder, name string) {
	if token, ok := logToken(name); ok {
		b.WriteString(token)
		return
	}
	b.WriteString(fmt.Sprintf("%q", name))
}

// OneLine escapes carriage returns and line feeds, so that s cannot start a
// new log line.
func OneLine(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r", `\r`), "\n", `\n`)
}
