package util

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// Redacted replaces the value of every header that is not on the allowlist of
// headerValue, so a credential (Authorization, Cookie, an API key, a CSRF token,
// or one under a name nobody thought of) cannot reach the log.
const Redacted = "[redacted]"

// headerValue returns the values of the header with the canonical name name
// when it is one whose value is safe to log (content negotiation, size and
// client type), and ok false for any other header. Each header is read with a
// constant name, so only these values can flow to the log.
func headerValue(h http.Header, name string) (values []string, ok bool) {
	switch name {
	case "Accept":
		return h["Accept"], true
	case "Accept-Encoding":
		return h["Accept-Encoding"], true
	case "Accept-Language":
		return h["Accept-Language"], true
	case "Content-Length":
		return h["Content-Length"], true
	case "Content-Type":
		return h["Content-Type"], true
	case "User-Agent":
		return h["User-Agent"], true
	}
	return nil, false
}

// RequestSummary describes a request for debug logging: the request line, the
// host and the headers, sorted by name. Only the allowlisted headers of
// headerValue show their values; every other header is listed by name with its
// value Redacted. The body is never read, so form fields such as passwords
// cannot reach the log.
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
		if values, ok := headerValue(r.Header, canonical); ok && name == canonical {
			for _, v := range values {
				writeHeader(&b, canonical, v)
			}
			continue
		}
		for range r.Header[name] {
			writeHeader(&b, canonical, Redacted)
		}
	}
	return b.String()
}

// writeHeader writes one `name: "value"` line, the value quoted with its line
// breaks escaped.
func writeHeader(b *strings.Builder, name, value string) {
	writeToken(b, name)
	// Sprintf, not Fprintf: %q escapes line breaks in the string it returns.
	b.WriteString(fmt.Sprintf(": %q\n", value))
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
