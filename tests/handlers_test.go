package tests

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/golangcollege/sessions"
	"github.com/gorilla/mux"

	"github.com/makeict/MESSforMakers/controllers"
	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
)

// fakeUsers is an in-memory controllers.Users that records what it was asked.
type fakeUsers struct {
	users     map[int]*models.User
	err       error
	created   []*models.User
	listCalls [][2]int
	listSort  []string
}

func (f *fakeUsers) Get(id int) (*models.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	u, ok := f.users[id]
	if !ok {
		return nil, errors.New("no such user")
	}
	return u, nil
}

func (f *fakeUsers) GetAll(count, page int, sortBy, _ string) ([]models.User, error) {
	f.listCalls = append(f.listCalls, [2]int{count, page})
	f.listSort = append(f.listSort, sortBy)
	if f.err != nil {
		return nil, f.err
	}
	var all []models.User
	for _, u := range f.users {
		all = append(all, *u)
	}
	return all, nil
}

func (f *fakeUsers) Create(u *models.User) error {
	if f.err != nil {
		return f.err
	}
	u.ID = 100 + len(f.created)
	f.created = append(f.created, u)
	return nil
}

func (f *fakeUsers) Update(*models.User) error { return nil }
func (f *fakeUsers) Delete(*models.User) error { return nil }

// fixture holds controllers initialised from the real templates, a fake user
// store and a logger that writes to a buffer.
type fixture struct {
	users   *fakeUsers
	logs    *bytes.Buffer
	session *sessions.Session
	userC   controllers.UserController
	staticC controllers.StaticController
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	// The views load templates/ relative to the working directory, as the server does.
	t.Chdir("..")
	f := &fixture{
		users:   &fakeUsers{users: map[int]*models.User{7: {ID: 7, Name: adaName, Email: adaEmail}}},
		logs:    &bytes.Buffer{},
		session: sessions.New([]byte(testSecret)),
	}
	logger := &util.Logger{Logger: log.New(f.logs, "", 0)}
	if err := f.userC.Initialize(&util.Config{}, f.users, logger, f.session); err != nil {
		t.Fatalf("user controller: %v", err)
	}
	if err := f.staticC.Initialize(&util.Config{}, f.users, logger, f.session); err != nil {
		t.Fatalf("static controller: %v", err)
	}
	return f
}

// serve runs h behind the session middleware, as the router does.
func (f *fixture) serve(h http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	f.session.Enable(h).ServeHTTP(rec, r)
	return rec
}

func bodyOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	b, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func postForm(target string, v url.Values) *http.Request {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestInitializeFailsWithoutTemplates(t *testing.T) {
	t.Chdir(t.TempDir())
	var uc controllers.UserController
	if err := uc.Initialize(&util.Config{}, &fakeUsers{}, &util.Logger{Logger: log.New(io.Discard, "", 0)}, sessions.New([]byte(testSecret))); err != nil {
		t.Fatalf("no templates is an empty cache, not an error: %v", err)
	}
	rec := httptest.NewRecorder()
	uc.Session.Enable(http.HandlerFunc(uc.SignupForm())).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/signup", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("signup form with no template: status %d, want 500", rec.Code)
	}
}

func TestStaticRootRendersIndex(t *testing.T) {
	f := newFixture(t)
	rec := f.serve(f.staticC.Root(), httptest.NewRequest(http.MethodGet, "/", nil))
	body := bodyOf(t, rec)
	if rec.Code != http.StatusOK || !strings.Contains(body, "data in map") || !strings.Contains(body, "Title here") {
		t.Errorf("status %d, body %q", rec.Code, body)
	}
}

func TestSignupFormRendersEmptyForm(t *testing.T) {
	f := newFixture(t)
	rec := f.serve(f.userC.SignupForm(), httptest.NewRequest(http.MethodGet, "/signup", nil))
	if rec.Code != http.StatusOK || !strings.Contains(bodyOf(t, rec), `name="`+controllers.FieldEmailConfirm+`"`) {
		t.Errorf("status %d", rec.Code)
	}
}

func TestListPassesPageAndSortToTheStore(t *testing.T) {
	f := newFixture(t)
	rec := f.serve(f.userC.List(), httptest.NewRequest(http.MethodGet, "/users?page=3&sort=dob", nil))
	if rec.Code != http.StatusOK || !strings.Contains(bodyOf(t, rec), adaEmail) {
		t.Errorf("status %d", rec.Code)
	}
	if len(f.users.listCalls) != 1 || f.users.listCalls[0] != [2]int{controllers.ListPageSize, 3} || f.users.listSort[0] != "dob" {
		t.Errorf("GetAll calls %v sorts %v", f.users.listCalls, f.users.listSort)
	}
}

func TestListReportsStoreErrorsAsServerErrors(t *testing.T) {
	f := newFixture(t)
	f.users.err = errors.New("db down")
	rec := f.serve(f.userC.List(), httptest.NewRequest(http.MethodGet, "/users", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(bodyOf(t, rec), "db down") {
		t.Errorf("status %d; the error must go to the log, not the page", rec.Code)
	}
	if !strings.Contains(f.logs.String(), "db down") {
		t.Errorf("log %q lacks the error", f.logs.String())
	}
}

func TestShow(t *testing.T) {
	f := newFixture(t)
	for _, tc := range []struct {
		id   string
		code int
		want string
	}{
		{"7", http.StatusOK, adaEmail},
		{"0", http.StatusBadRequest, ""},
		{"99999999999", http.StatusBadRequest, ""},
		{"8", http.StatusInternalServerError, ""},
	} {
		r := mux.SetURLVars(httptest.NewRequest(http.MethodGet, "/user/"+tc.id, nil), map[string]string{"id": tc.id})
		rec := f.serve(f.userC.Show(), r)
		if rec.Code != tc.code || !strings.Contains(bodyOf(t, rec), tc.want) {
			t.Errorf("id %s: status %d, want %d", tc.id, rec.Code, tc.code)
		}
	}
}

func TestNewSavesValidSignupAndRedirects(t *testing.T) {
	f := newFixture(t)
	rec := f.serve(f.userC.New(), postForm("/signup", goodSignup()))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/user/100" {
		t.Fatalf("status %d location %q", rec.Code, rec.Header().Get("Location"))
	}
	if len(f.users.created) != 1 {
		t.Fatalf("created %d users", len(f.users.created))
	}
	u := f.users.created[0]
	if u.Name != adaName || u.Email != adaEmail || u.MembershipStatus != 1 || u.MembershipOption != 3 || !u.TextOK {
		t.Errorf("saved %+v", u)
	}
}

func TestNewRedisplaysInvalidFormWithoutPasswords(t *testing.T) {
	f := newFixture(t)
	v := goodSignup()
	v.Set(controllers.FieldEmailConfirm, "someone-else@example.org")
	rec := f.serve(f.userC.New(), postForm("/signup", v))
	body := bodyOf(t, rec)
	if rec.Code != http.StatusOK || !strings.Contains(body, "There were errors saving the form") {
		t.Errorf("status %d", rec.Code)
	}
	if strings.Contains(body, adaPassword) {
		t.Error("the password was sent back to the browser")
	}
	if len(f.users.created) != 0 {
		t.Error("an invalid form was saved")
	}
}

func TestNewHidesStoreErrorsFromTheVisitor(t *testing.T) {
	f := newFixture(t)
	f.users.err = errors.New("duplicate key value violates unique constraint")
	rec := f.serve(f.userC.New(), postForm("/signup", goodSignup()))
	body := bodyOf(t, rec)
	if rec.Code != http.StatusOK || !strings.Contains(body, "Could not save user") || strings.Contains(body, "duplicate key") {
		t.Errorf("status %d", rec.Code)
	}
	if strings.Contains(body, adaPassword) {
		t.Error("the password was sent back to the browser")
	}
	if !strings.Contains(f.logs.String(), "duplicate key") {
		t.Errorf("log %q lacks the error", f.logs.String())
	}
}

func TestNewRejectsUnparsableBody(t *testing.T) {
	f := newFixture(t)
	r := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader("%zz"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := f.serve(f.userC.New(), r); rec.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", rec.Code)
	}
}

func TestUnimplementedLoginHandlersSayso(t *testing.T) {
	f := newFixture(t)
	for name, h := range map[string]http.HandlerFunc{
		"login form": f.userC.LoginForm(),
		"login user": f.userC.LoginUser(),
		"logout":     f.userC.Logout(),
	} {
		rec := f.serve(h, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusInternalServerError || !strings.Contains(bodyOf(t, rec), "not implemented") {
			t.Errorf("%s: status %d", name, rec.Code)
		}
	}
}
