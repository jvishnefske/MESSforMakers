package tests

import (
	"net/url"
	"testing"

	"github.com/makeict/MESSforMakers/controllers"
	"github.com/makeict/MESSforMakers/util"
)

const (
	adaName     = "Ada Lovelace"
	adaEmail    = "ada@example.org"
	adaPassword = "analytical"
	adaYear     = "1985"
)

func goodSignup() url.Values {
	return url.Values{
		controllers.FieldName:             {adaName},
		controllers.FieldEmail:            {adaEmail},
		controllers.FieldEmailConfirm:     {adaEmail},
		controllers.FieldPassword:         {adaPassword},
		controllers.FieldPasswordConfirm:  {adaPassword},
		controllers.FieldDOBMonth:         {"12"},
		controllers.FieldDOBDay:           {"10"},
		controllers.FieldDOBYear:          {adaYear},
		controllers.FieldPhone:            {"316-555-0100"},
		controllers.FieldTextOK:           {"on"},
		controllers.FieldMemberSignup:     {"on"},
		controllers.FieldMembershipOption: {"3"},
	}
}

func TestValidateSignupAccepts(t *testing.T) {
	s, ok := controllers.ValidateSignup(util.NewForm(goodSignup()), fixedNow)
	if !ok {
		t.Fatal("good form rejected")
	}
	if s.Name != adaName || s.Email != adaEmail || s.Password != adaPassword || !s.TextOK || s.MembershipOption != 3 {
		t.Errorf("signup = %+v", s)
	}
	if s.DOB.Year() != 1985 || s.DOB.Month() != 12 || s.DOB.Day() != 10 {
		t.Errorf("dob = %v", s.DOB)
	}
}

func TestValidateSignupRejects(t *testing.T) {
	set := func(kv ...string) func(url.Values) {
		return func(v url.Values) {
			for i := 0; i+1 < len(kv); i += 2 {
				v.Set(kv[i], kv[i+1])
			}
		}
	}
	cases := map[string]func(url.Values){
		"missing name":          func(v url.Values) { v.Del(controllers.FieldName) },
		"emails differ":         set(controllers.FieldEmailConfirm, "eve@example.org"),
		"passwords differ":      set(controllers.FieldPasswordConfirm, "different"),
		"short password":        set(controllers.FieldPassword, "abc", controllers.FieldPasswordConfirm, "abc"),
		"bad email":             set(controllers.FieldEmail, "ada", controllers.FieldEmailConfirm, "ada"),
		"bad phone":             set(controllers.FieldPhone, "call me"),
		"bad date":              set(controllers.FieldDOBMonth, "13"),
		"future date":           set(controllers.FieldDOBYear, "2027"),
		"option out of range":   set(controllers.FieldMembershipOption, "9"),
		"member without option": func(v url.Values) { v.Del(controllers.FieldMembershipOption) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			v := goodSignup()
			mutate(v)
			form := util.NewForm(v)
			if s, ok := controllers.ValidateSignup(form, fixedNow); ok || s != nil {
				t.Fatalf("accepted: %+v", s)
			}
			if form.Valid() {
				t.Error("rejected form carries no errors")
			}
		})
	}
}

func TestValidateSignupNonMember(t *testing.T) {
	v := goodSignup()
	v.Del(controllers.FieldMemberSignup)
	v.Del(controllers.FieldMembershipOption)
	s, ok := controllers.ValidateSignup(util.NewForm(v), fixedNow)
	if !ok || s.MembershipOption != 0 {
		t.Fatalf("non-member signup: %+v, %v", s, ok)
	}
}

func TestParseListQuery(t *testing.T) {
	cases := []struct {
		q        string
		page     int
		sortedBy string
	}{
		{"", 1, ""},
		{"page=3&sort=name", 3, "name"},
		{"page=2&sort=dob", 2, "dob"},
		{"page=-1&sort=password", 1, ""},
		{"sort=name%3BDROP", 1, ""},
	}
	for _, tc := range cases {
		q, err := url.ParseQuery(tc.q)
		if err != nil {
			t.Fatal(err)
		}
		page, sort := controllers.ParseListQuery(q)
		if page != tc.page || sort != tc.sortedBy {
			t.Errorf("ParseListQuery(%q) = %d, %q; want %d, %q", tc.q, page, sort, tc.page, tc.sortedBy)
		}
	}
}
