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
	r.Header["X-Evil\nFAKE"] = []string{"v"}
	r.Header[""] = []string{"empty"}
	got := util.RequestSummary(r)
	if strings.Contains(got, "\nFAKE") {
		t.Fatalf("header name can forge log lines:\n%s", got)
	}
	if !strings.Contains(got, `"X-Evil\nFAKE": "v"`) || !strings.Contains(got, `"": "empty"`) {
		t.Errorf("invalid names not quoted:\n%s", got)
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
