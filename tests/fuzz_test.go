package tests

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/makeict/MESSforMakers/controllers"
	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
)

// FuzzValidateSignup feeds arbitrary url-encoded signup bodies through the signup
// validation and checks that anything it accepts really meets every rule.
func FuzzValidateSignup(f *testing.F) {
	f.Add(goodSignup().Encode())
	nonMember := goodSignup()
	nonMember.Del(controllers.FieldMemberSignup)
	f.Add(nonMember.Encode())
	f.Add("")
	f.Add("name=x&email=a%40b&email2=a%40b&password=pass&password2=pass&phone=%28316%29555-0100&dob.mm=2&dob.dd=29&dob.yyyy=2000&membersignup=off")
	f.Fuzz(func(t *testing.T, body string) {
		v, err := url.ParseQuery(body)
		if err != nil {
			return
		}
		s, ok := controllers.ValidateSignup(util.NewForm(v), fixedNow)
		if !ok {
			if s != nil {
				t.Fatal("rejected form returned values")
			}
			return
		}
		checkAcceptedSignup(t, v, s)
	})
}

func checkAcceptedSignup(t *testing.T, v url.Values, s *controllers.Signup) {
	t.Helper()
	checkSignupText(t, v, s)
	checkSignupLimits(t, s)
	checkSignupDOB(t, v, s)
	checkSignupMembership(t, v, s)
}

func checkSignupText(t *testing.T, v url.Values, s *controllers.Signup) {
	t.Helper()
	if s.Name != v.Get(controllers.FieldName) || s.Email != v.Get(controllers.FieldEmail) ||
		s.Password != v.Get(controllers.FieldPassword) || s.Phone != v.Get(controllers.FieldPhone) {
		t.Fatalf("values changed: %+v from %v", s, v)
	}
	if v.Get(controllers.FieldEmailConfirm) != s.Email || v.Get(controllers.FieldPasswordConfirm) != s.Password {
		t.Fatal("unconfirmed email or password accepted")
	}
	for _, val := range []string{s.Name, s.Email, s.Password, s.Phone} {
		if strings.TrimSpace(val) == "" {
			t.Fatal("blank required field accepted")
		}
	}
}

func checkSignupLimits(t *testing.T, s *controllers.Signup) {
	t.Helper()
	switch {
	case utf8.RuneCountInString(s.Name) > controllers.MaxNameLen:
		t.Fatal("over-long name accepted")
	case utf8.RuneCountInString(s.Password) < controllers.MinPasswordLen:
		t.Fatal("short password accepted")
	case len(s.Password) > models.MaxPasswordBytes:
		t.Fatal("password bcrypt would truncate accepted")
	case !util.EmailRegEx.MatchString(s.Email) || !util.PhoneRegEx.MatchString(s.Phone):
		t.Fatal("email or phone accepted without matching its pattern")
	}
}

func checkSignupDOB(t *testing.T, v url.Values, s *controllers.Signup) {
	t.Helper()
	if s.DOB.After(fixedNow) || s.DOB.Year() < util.MinDOBYear {
		t.Fatalf("date of birth %v out of range", s.DOB)
	}
	m, errM := strconv.Atoi(v.Get(controllers.FieldDOBMonth))
	d, errD := strconv.Atoi(v.Get(controllers.FieldDOBDay))
	if errM != nil || errD != nil || int(s.DOB.Month()) != m || s.DOB.Day() != d || s.DOB.Format("2006") != v.Get(controllers.FieldDOBYear) {
		t.Fatalf("date fields %v parsed as %v", v, s.DOB)
	}
}

func checkSignupMembership(t *testing.T, v url.Values, s *controllers.Signup) {
	t.Helper()
	option := v.Get(controllers.FieldMembershipOption)
	if v.Get(controllers.FieldMemberSignup) != "on" {
		if s.MembershipOption != 0 {
			t.Fatal("non-member got a membership option")
		}
		return
	}
	if s.MembershipOption < 1 || s.MembershipOption > 6 || strconv.Itoa(s.MembershipOption) != option {
		t.Fatalf("membership option %q gave %d", option, s.MembershipOption)
	}
}

// FuzzParseListQuery checks that any query string gives a page in range and a
// sort column from the allowed list.
func FuzzParseListQuery(f *testing.F) {
	for _, seed := range []string{"", "page=2&sort=name", "page=1e3", "page=-1&sort=dob", "sort=%00&page=%2B4", "page=1000001"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		q, err := url.ParseQuery(raw)
		if err != nil {
			return
		}
		page, sort := controllers.ParseListQuery(q)
		if page < 1 || page > util.MaxPage {
			t.Fatalf("page %d out of range for %q", page, raw)
		}
		if sort != "" && sort != "name" && sort != "dob" {
			t.Fatalf("sort %q let through for %q", sort, raw)
		}
		if n, err := strconv.Atoi(q.Get("page")); err == nil && n >= 1 && n <= util.MaxPage && page != n {
			t.Fatalf("page %d read as %d", n, page)
		}
	})
}

// FuzzIntOK checks the bounds and that accepted values are the integer written.
func FuzzIntOK(f *testing.F) {
	f.Add("42", 1, 100)
	f.Add("-0", -5, 5)
	f.Add("+7", 0, 10)
	f.Add("9223372036854775808", 0, 1)
	f.Fuzz(func(t *testing.T, s string, lo, hi int) {
		n, ok := util.IntOK(s, lo, hi)
		if !ok {
			if n != 0 {
				t.Fatalf("rejected %q but returned %d", s, n)
			}
			return
		}
		if n < lo || n > hi {
			t.Fatalf("IntOK(%q, %d, %d) = %d", s, lo, hi, n)
		}
		if m, err := strconv.Atoi(s); err != nil || m != n {
			t.Fatalf("IntOK(%q) = %d, Atoi gives %d, %v", s, n, m, err)
		}
	})
}

// FuzzRequestSummary checks that credential headers never reach the debug log,
// whatever their name's case or value, and that no value can start a new log line.
func FuzzRequestSummary(f *testing.F) {
	f.Add("Cookie", "session=abc", "/signup?x=1", "note")
	f.Add("authorization", "Bearer t", "/", "a\nFAKE: b")
	f.Add("X-Api-Key", "\x00", "/%0a", "\r\n")
	f.Fuzz(func(t *testing.T, name, secret, path, note string) {
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		if _, err := url.ParseRequestURI(path); err != nil {
			return
		}
		r := httptest.NewRequest("GET", "http://example.org/", nil)
		r.URL, _ = url.ParseRequestURI(path)
		r.Header["Cookie"] = []string{secret}
		r.Header["Authorization"] = []string{secret}
		r.Header[name] = append(r.Header[name], secret)
		r.Header["X-Note"] = []string{note}

		got := util.RequestSummary(r)

		checkRedacted(t, got, "Cookie", "Authorization")
		if isSensitiveHeader(name) && secret != util.Redacted && secret != note && strings.Contains(got, fmt.Sprintf(": %q\n", secret)) {
			t.Fatalf("value of %q leaked:\n%s", name, got)
		}
		checkOneEntryPerLine(t, got)
	})
}

var sensitiveHeaderNames = map[string]bool{
	"cookie": true, "authorization": true, "proxy-authorization": true,
	"set-cookie": true, "x-api-key": true, "x-csrf-token": true,
}

func isSensitiveHeader(name string) bool {
	return sensitiveHeaderNames[strings.ToLower(name)]
}

func checkRedacted(t *testing.T, summary string, headers ...string) {
	t.Helper()
	for _, h := range headers {
		if !strings.Contains(summary, h+": \""+util.Redacted+"\"\n") {
			t.Fatalf("%s not redacted:\n%s", h, summary)
		}
	}
}

// checkOneEntryPerLine fails when any line after the request line is not a
// `name: "quoted value"` entry, which is how a forged log line would show.
func checkOneEntryPerLine(t *testing.T, summary string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(summary, "\n"), "\n")
	for _, l := range lines[1:] {
		if !strings.Contains(l, ": \"") || !strings.HasSuffix(l, "\"") {
			t.Fatalf("value broke out of its line %q:\n%s", l, summary)
		}
	}
}
