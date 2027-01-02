package tests

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/util"
)

func TestRequestSummaryRedactsCredentials(t *testing.T) {
	r := httptest.NewRequest("POST", "/signup?x=1", strings.NewReader("password=hunter2"))
	r.Header.Set("Cookie", "session=abc123")
	r.Header.Set("Authorization", "Bearer tok")
	r.Header.Set("X-Api-Key", "k3y")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	got := util.RequestSummary(r)

	for _, secret := range []string{"abc123", "Bearer tok", "k3y", "hunter2"} {
		if strings.Contains(got, secret) {
			t.Errorf("summary leaks %q:\n%s", secret, got)
		}
	}
	for _, want := range []string{"POST /signup?x=1 HTTP/1.1", `Content-Type: "application/x-www-form-urlencoded"`, `Cookie: "` + util.Redacted + `"`} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
}

func TestRequestSummaryEscapesControlCharacters(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header["X-Note"] = []string{"line1\nFAKE: entry"}
	got := util.RequestSummary(r)
	if strings.Contains(got, "\nFAKE") {
		t.Fatalf("header value can forge log lines:\n%s", got)
	}
}

func TestRequestSummaryNonCanonicalHeaderName(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header["cookie"] = []string{"raw-secret"}
	if got := util.RequestSummary(r); strings.Contains(got, "raw-secret") {
		t.Fatalf("lower-case header name bypasses redaction:\n%s", got)
	}
}

func TestRequestSummaryQuotesInvalidHeaderNames(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header["X-Evil\nFAKE"] = []string{"evil-value"}
	r.Header[""] = []string{"empty-value"}
	got := util.RequestSummary(r)
	if strings.Contains(got, "\nFAKE") {
		t.Fatalf("header name can forge log lines:\n%s", got)
	}
	if !strings.Contains(got, `"X-Evil\nFAKE": "`) || !strings.Contains(got, `"": "`) {
		t.Errorf("invalid names not quoted:\n%s", got)
	}
	for _, value := range []string{"evil-value", "empty-value"} {
		if strings.Contains(got, value) {
			t.Errorf("value %q of a header off the allowlist is logged:\n%s", value, got)
		}
	}
}

func TestRequestSummaryNeverLogsAuthorizationOrCookieValues(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header["Authorization"] = []string{"Bearer auth-secret", "Basic dXNlcjpwYXNz"}
	r.Header["Cookie"] = []string{"session=cookie-secret"}
	r.Header["authorization"] = []string{"lower-auth-secret"}
	r.Header["COOKIE"] = []string{"upper-cookie-secret"}
	r.Header["Proxy-Authorization"] = []string{"proxy-secret"}
	got := util.RequestSummary(r)
	for _, secret := range []string{"auth-secret", "dXNlcjpwYXNz", "cookie-secret", "lower-auth-secret", "upper-cookie-secret", "proxy-secret", "Bearer", "Basic", "session="} {
		if strings.Contains(got, secret) {
			t.Errorf("summary leaks %q:\n%s", secret, got)
		}
	}
	for _, want := range []string{
		"Authorization: \"" + util.Redacted + "\"\nAuthorization: \"" + util.Redacted + "\"\n",
		"Cookie: \"" + util.Redacted + "\"\n",
		"Proxy-Authorization: \"" + util.Redacted + "\"\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
}

func TestRequestSummaryLogsOnlyAllowlistedHeaderValues(t *testing.T) {
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("Accept", "text/html")
	r.Header.Set("Accept-Encoding", "gzip")
	r.Header.Set("Accept-Language", "en")
	r.Header.Set("Content-Length", "12")
	r.Header.Set("Content-Type", "text/plain")
	r.Header.Set("User-Agent", "ua\nFAKE: entry")
	r.Header.Set("X-Request-Id", "rid-123")
	r.Header["content-type"] = []string{"non-canonical-key"}
	got := util.RequestSummary(r)
	for _, want := range []string{
		`Accept: "text/html"`, `Accept-Encoding: "gzip"`, `Accept-Language: "en"`, `Content-Length: "12"`,
		`Content-Type: "text/plain"`, `User-Agent: "ua\nFAKE: entry"`, `X-Request-Id: "` + util.Redacted + `"`,
		`Content-Type: "` + util.Redacted + `"`, `Host: "example.com"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("summary lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "rid-123") || strings.Contains(got, "non-canonical-key") || strings.Contains(got, "\nFAKE") {
		t.Errorf("summary logs a value off the allowlist or a forged line:\n%s", got)
	}
}

func TestRequestSummaryQuotesInvalidMethods(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Method = "GET\nFAKE"
	got := util.RequestSummary(r)
	if !strings.HasPrefix(got, `"GET\nFAKE" / HTTP/1.1`+"\n") {
		t.Errorf("invalid method not quoted:\n%s", got)
	}
	r.Method = ""
	if got := util.RequestSummary(r); !strings.HasPrefix(got, `"" / HTTP/1.1`+"\n") {
		t.Errorf("empty method not quoted:\n%s", got)
	}
}

func TestOneLineEscapesLineBreaks(t *testing.T) {
	for in, want := range map[string]string{
		"GET":               "GET",
		"/a\r\nFAKE: entry": `/a\r\nFAKE: entry`,
		"":                  "",
	} {
		if got := util.OneLine(in); got != want {
			t.Errorf("OneLine(%q) = %q, want %q", in, got, want)
		}
	}
}
