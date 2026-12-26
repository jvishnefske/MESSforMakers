package tests

import (
	"net/url"
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/util"
)

const fieldName = "name"

func formWith(kv ...string) *util.Form {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return util.NewForm(v)
}

func TestRequired(t *testing.T) {
	f := formWith(fieldName, "  ", "email", "a@b.c")
	f.Required(fieldName, "email", "phone")
	if f.Errors.Get(fieldName) == "" || f.Errors.Get("phone") == "" {
		t.Error("blank and missing fields must be reported")
	}
	if f.Errors.Get("email") != "" {
		t.Error("filled field reported")
	}
	if f.Valid() {
		t.Error("form with errors reported valid")
	}
}

func TestRequiredIf(t *testing.T) {
	f := formWith()
	f.RequiredIf("membershipoption", false)
	if !f.Valid() {
		t.Error("RequiredIf(false) must not require the field")
	}
	f.RequiredIf("membershipoption", true)
	if f.Valid() {
		t.Error("RequiredIf(true) must require the field")
	}
}

func TestLengthsCountCharactersAndBytes(t *testing.T) {
	f := formWith(fieldName, "héllo", "password", strings.Repeat("é", 40))
	f.MinLength(fieldName, 5)
	f.MaxLength(fieldName, 5)
	if !f.Valid() {
		t.Errorf("5 characters must satisfy min and max 5: %v", f.Errors)
	}
	f.MaxLength("password", 40)
	if !f.Valid() {
		t.Error("40 characters must satisfy MaxLength 40")
	}
	f.MaxBytes("password", 72)
	if f.Errors.Get("password") == "" {
		t.Error("80 bytes must fail MaxBytes 72")
	}
	g := formWith(fieldName, "abc")
	g.MinLength(fieldName, 4)
	g.MaxLength(fieldName, 2)
	if got := g.Errors.Get(fieldName); !strings.Contains(got, "too short") || !strings.Contains(got, "too long") {
		t.Errorf("errors = %q", got)
	}
}

func TestPermittedValuesAndPatterns(t *testing.T) {
	f := formWith("opt", "7", "email", "not-an-email", "phone", "(316) 555-0100", "sort", "name")
	f.PermittedValues("opt", "1", "2")
	f.PermittedValues("sort", "name", "dob")
	f.MatchPattern("email", util.EmailRegEx)
	f.MatchPattern("phone", util.PhoneRegEx)
	f.PermittedValues("absent", "x")
	f.MatchPattern("absent", util.EmailRegEx)
	if f.Errors.Get("opt") == "" || f.Errors.Get("email") == "" {
		t.Errorf("bad option and email must be reported: %v", f.Errors)
	}
	if f.Errors.Get("phone") != "" || f.Errors.Get("sort") != "" || f.Errors.Get("absent") != "" {
		t.Errorf("good or empty values reported: %v", f.Errors)
	}
}

func TestMatchField(t *testing.T) {
	f := formWith("password", "a", "password2", "b")
	f.MatchField("password", "password2")
	if f.Errors.Get("password2") == "" {
		t.Error("mismatch must be reported on the confirm field")
	}
	g := formWith("password", "a")
	g.MatchField("password", "password2")
	if !g.Valid() {
		t.Error("an empty confirm field is left to Required")
	}
}
