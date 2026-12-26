package controllers

import (
	"net/url"
	"strconv"
	"time"

	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
)

// Signup form field names.
const (
	FieldName             = "name"
	FieldEmail            = "email"
	FieldEmailConfirm     = "email2"
	FieldPassword         = "password"
	FieldPasswordConfirm  = "password2"
	FieldPhone            = "phone"
	FieldDOBMonth         = "dob.mm"
	FieldDOBDay           = "dob.dd"
	FieldDOBYear          = "dob.yyyy"
	FieldTextOK           = "oktotext"
	FieldMemberSignup     = "membersignup"
	FieldMembershipOption = "membershipoption"
	fieldDOB              = "dob"
	checkboxOn            = "on"
)

// Limits on signup form fields and the user list.
const (
	MinPasswordLen = 4
	MaxNameLen     = 255
	MaxEmailLen    = 255
	MaxPhoneLen    = 15
	ListPageSize   = 20
)

// Signup holds the values of a signup form that passed validation.
type Signup struct {
	Name             string
	Email            string
	Password         string
	Phone            string
	DOB              time.Time
	TextOK           bool
	MembershipOption int
}

// ValidateSignup checks a submitted signup form against the current time. When it
// returns ok, the Signup holds the values to save; otherwise form.Errors says what
// to fix.
func ValidateSignup(form *util.Form, now time.Time) (*Signup, bool) {
	memberSignup := form.Get(FieldMemberSignup) == checkboxOn

	form.Required(FieldName, FieldEmail, FieldEmailConfirm, FieldPassword, FieldPasswordConfirm,
		FieldDOBMonth, FieldDOBDay, FieldDOBYear, FieldPhone)
	form.RequiredIf(FieldMembershipOption, memberSignup)
	form.PermittedValues(FieldMembershipOption, "1", "2", "3", "4", "5", "6")
	form.MatchField(FieldEmail, FieldEmailConfirm)
	form.MatchField(FieldPassword, FieldPasswordConfirm)
	form.MinLength(FieldPassword, MinPasswordLen)
	form.MaxBytes(FieldPassword, models.MaxPasswordBytes)
	form.MaxLength(FieldName, MaxNameLen)
	form.MaxLength(FieldEmail, MaxEmailLen)
	form.MaxLength(FieldPhone, MaxPhoneLen)
	form.MatchPattern(FieldEmail, util.EmailRegEx)
	form.MatchPattern(FieldPhone, util.PhoneRegEx)

	dob, err := util.ParseDOB(form.Get(FieldDOBMonth), form.Get(FieldDOBDay), form.Get(FieldDOBYear), now)
	if err != nil {
		form.Errors.Add(fieldDOB, "Could not recognize date")
	}

	if !form.Valid() {
		return nil, false
	}

	s := &Signup{
		Name:     form.Get(FieldName),
		Email:    form.Get(FieldEmail),
		Password: form.Get(FieldPassword),
		Phone:    form.Get(FieldPhone),
		DOB:      dob,
		TextOK:   form.Get(FieldTextOK) == checkboxOn,
	}
	if memberSignup {
		// PermittedValues and RequiredIf above limit this to the strings 1 to 6.
		s.MembershipOption, _ = strconv.Atoi(form.Get(FieldMembershipOption))
	}
	return s, true
}

// ParseListQuery reads the page number and sort column of the user list from its
// query string. A missing or unknown sort column gives "".
func ParseListQuery(q url.Values) (page int, sort string) {
	form := util.NewForm(q)
	page = util.ParsePage(form.Get("page"))
	form.PermittedValues("sort", "name", "dob")
	if form.Valid() {
		sort = form.Get("sort")
	}
	return page, sort
}
