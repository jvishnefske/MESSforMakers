package main

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"

	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func testConfig() *util.Config {
	cfg := &util.Config{}
	cfg.App.Host, cfg.App.Port = "127.0.0.1", 8443
	cfg.App.SessionSecret = testSecret
	return cfg
}

// testApp builds the application around a mock database and a logger that
// writes to the returned buffer.
func testApp(t *testing.T, cfg *util.Config) (*application, *bytes.Buffer) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	logs := &bytes.Buffer{}
	app, err := buildApplication(cfg, &util.Logger{Logger: log.New(logs, "", 0)}, sqlx.NewDb(db, "postgres"))
	if err != nil {
		t.Fatalf("buildApplication: %v", err)
	}
	return app, logs
}

func do(app *application, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.Router.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestRoutes(t *testing.T) {
	app, logs := testApp(t, testConfig())
	for _, tc := range []struct {
		method, target string
		code           int
		want           string
	}{
		{http.MethodGet, "/", http.StatusOK, "data in map"},
		{http.MethodGet, "/signup", http.StatusOK, "<form"},
		{http.MethodGet, "/login", http.StatusInternalServerError, "login form not implemented"},
		{http.MethodPost, "/logout", http.StatusInternalServerError, "logout not implemented"},
		{http.MethodGet, "/user", http.StatusOK, "no handler for currently logged in user"},
		{http.MethodPost, "/user/3?_method=delete", http.StatusOK, "no handler for delete user"},
		{http.MethodPost, "/user/3?_method=patch", http.StatusOK, "no handler for save user update to db"},
		{http.MethodPost, "/user/3", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/no/such/page", http.StatusNotFound, ""},
		{http.MethodGet, "/assets/css/style.css", http.StatusOK, ""},
		{http.MethodGet, "/assets/css/", http.StatusNotFound, ""},
		{http.MethodGet, "/assets/missing.css", http.StatusNotFound, ""},
	} {
		rec := do(app, tc.method, tc.target)
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s %s: status %d, want %d with %q", tc.method, tc.target, rec.Code, tc.code, tc.want)
		}
		if rec.Header().Get("X-Frame-Options") != "deny" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s %s: security headers missing", tc.method, tc.target)
		}
		if rec.Header().Get("Strict-Transport-Security") != "" {
			t.Errorf("%s %s: HSTS sent without TLS", tc.method, tc.target)
		}
	}
	if !strings.Contains(logs.String(), "[GET] /signup") {
		t.Errorf("requests not logged: %q", logs.String())
	}
	if strings.Contains(logs.String(), "Received request") {
		t.Error("request dump logged although dump_request is off")
	}
}

func TestTLSConfigSendsHSTSAndSecureCookies(t *testing.T) {
	cfg := testConfig()
	cfg.App.TLSCertFile, cfg.App.TLSKeyFile = "cert.pem", "key.pem"
	app, _ := testApp(t, cfg)
	if !app.Session.Secure {
		t.Error("session cookie not marked Secure under TLS")
	}
	if got := do(app, http.MethodGet, "/").Header().Get("Strict-Transport-Security"); got != "max-age=31536000" {
		t.Errorf("HSTS = %q", got)
	}
}

func TestLoggingHandlerDumpsRedactedRequestWhenEnabled(t *testing.T) {
	logs := &bytes.Buffer{}
	app := &application{Logger: &util.Logger{Logger: log.New(logs, "", 0), DumpRequest: true}}
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r.Header.Set("Cookie", "session=secret-value")
	app.loggingHandler(http.NotFoundHandler()).ServeHTTP(httptest.NewRecorder(), r)
	if !strings.Contains(logs.String(), "Received request") || strings.Contains(logs.String(), "secret-value") {
		t.Errorf("dump = %q", logs.String())
	}
}

func TestRecoverPanicAnswers500AndLogs(t *testing.T) {
	logs := &bytes.Buffer{}
	app := &application{Logger: &util.Logger{Logger: log.New(logs, "", 0)}}
	rec := httptest.NewRecorder()
	app.recoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError || rec.Header().Get("Connection") != "close" {
		t.Errorf("status %d, Connection %q", rec.Code, rec.Header().Get("Connection"))
	}
	if !strings.Contains(logs.String(), "Panic recovered: boom") {
		t.Errorf("log = %q", logs.String())
	}
}

func TestBuildApplicationNeedsTemplates(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Join("templates", "user"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("templates", "user", "bad.gohtml"), []byte("{{end}}"), 0600); err != nil {
		t.Fatal(err)
	}
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	logger := &util.Logger{Logger: log.New(&bytes.Buffer{}, "", 0)}
	if _, err := buildApplication(testConfig(), logger, sqlx.NewDb(db, "postgres")); err == nil ||
		!strings.Contains(err.Error(), "user controller") {
		t.Errorf("err = %v", err)
	}
	if err := os.MkdirAll(filepath.Join("templates", "static"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join("templates", "user", "bad.gohtml"), filepath.Join("templates", "static", "bad.gohtml")); err != nil {
		t.Fatal(err)
	}
	if _, err := buildApplication(testConfig(), logger, sqlx.NewDb(db, "postgres")); err == nil ||
		!strings.Contains(err.Error(), "static routes") {
		t.Errorf("err = %v", err)
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := testConfig()
	cfg.Database.SSL, cfg.Database.Username, cfg.Database.Password = "require", "mess", "pw"
	cfg.Database.Host, cfg.Database.Port, cfg.Database.Database = "db.local", 5433, "makeict"
	want := "sslmode=require user=mess password=pw host=db.local port=5433 dbname=makeict"
	if got := databaseDSN(cfg); got != want {
		t.Errorf("databaseDSN = %q, want %q", got, want)
	}
}

func TestNewServerTimeoutsAndTLSFloor(t *testing.T) {
	app, _ := testApp(t, testConfig())
	srv := newServer(app.Config, app)
	if srv.Addr != "127.0.0.1:8443" || srv.Handler == nil || srv.ReadTimeout == 0 || srv.WriteTimeout == 0 || srv.IdleTimeout == 0 {
		t.Errorf("server = %+v", srv)
	}
	if srv.TLSConfig.MinVersion < 0x0303 {
		t.Errorf("TLS floor %x is below TLS 1.2", srv.TLSConfig.MinVersion)
	}
}

func writeTestConfig(t *testing.T, dbPort int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	body := `{"database_settings":{"host":"127.0.0.1","port":` + strconv.Itoa(dbPort) +
		`,"sslmode":"disable","username":"u","database":"d"},"app_settings":{"host":"127.0.0.1","port":8080,"session_secret":"` +
		testSecret + `"},"logger_settings":{}}`
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func neverStart(*util.Config, *application, *http.Server) error {
	return errors.New("start must not be reached")
}

func TestRunStopsOnConfigErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	err := run(filepath.Join(t.TempDir(), "missing.json"), neverStart)
	if err == nil || !strings.Contains(err.Error(), "Cannot load the configuration") {
		t.Errorf("err = %v", err)
	}
}

func TestRunStopsWhenTheDatabaseIsUnreachable(t *testing.T) {
	cfg := writeTestConfig(t, 1) // nothing listens on port 1
	t.Chdir(t.TempDir())         // the log file is created in the working directory
	t.Setenv(util.EnvSessionSecret, "")
	err := run(cfg, neverStart)
	if err == nil || !strings.Contains(err.Error(), "Could not create the application") {
		t.Errorf("err = %v", err)
	}
	if _, statErr := os.Stat("makeict.log"); statErr != nil {
		t.Errorf("log file not created: %v", statErr)
	}
}

func TestRunStopsWhenTheLogCannotBeOpened(t *testing.T) {
	cfg := writeTestConfig(t, 1)
	t.Chdir(t.TempDir())
	if err := os.Mkdir("makeict.log", 0700); err != nil { // a directory can't be opened for append
		t.Fatal(err)
	}
	if err := run(cfg, neverStart); err == nil || !strings.Contains(err.Error(), "Error creating logger") {
		t.Errorf("err = %v", err)
	}
}

func TestServeReportsListenErrors(t *testing.T) {
	app, logs := testApp(t, testConfig())
	cfg := testConfig()
	cfg.App.Host, cfg.App.Port = "256.0.0.1", 1 // not an address, so Listen fails at once
	if err := serve(cfg, app, newServer(cfg, app)); err == nil {
		t.Error("plain HTTP listen on a bad address returned no error")
	}
	cfg.App.TLSCertFile, cfg.App.TLSKeyFile = filepath.Join(t.TempDir(), "none.pem"), filepath.Join(t.TempDir(), "none.key")
	if err := serve(cfg, app, newServer(cfg, app)); err == nil {
		t.Error("TLS listen without a certificate returned no error")
	}
	if !strings.Contains(logs.String(), "without TLS") || !strings.Contains(logs.String(), "with TLS") {
		t.Errorf("start lines not logged: %q", logs.String())
	}
}

func TestRunBuildsTheAppAndStartsTheServer(t *testing.T) {
	cfg := writeTestConfig(t, 5432)
	repo, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// Run in a scratch directory (run creates makeict.log there) that sees the real templates.
	t.Chdir(t.TempDir())
	if err := os.Symlink(filepath.Join(repo, "templates"), "templates"); err != nil {
		t.Fatal(err)
	}
	mockDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer mockDB.Close()
	var gotDSN string
	initDB = func(dsn string) (*sqlx.DB, error) {
		gotDSN = dsn
		return sqlx.NewDb(mockDB, "postgres"), nil
	}
	defer func() { initDB = models.InitDB }()
	t.Setenv(util.EnvSessionSecret, "")

	var started *http.Server
	err = run(cfg, func(c *util.Config, app *application, srv *http.Server) error {
		started = srv
		if app.Router == nil || app.DB == nil || c.App.Port != 8080 {
			t.Errorf("application not wired: %+v", app)
		}
		return nil
	})
	if err != nil || started == nil || started.Addr != "127.0.0.1:8080" {
		t.Errorf("run = %v, server %+v", err, started)
	}
	if !strings.Contains(gotDSN, "port=5432") {
		t.Errorf("DSN = %q", gotDSN)
	}
	if err := run(cfg, neverStart); err == nil || err.Error() != "start must not be reached" {
		t.Errorf("start error not returned: %v", err)
	}
	// A log file that cannot be closed at the end (here start already closed it)
	// is reported, as log lines may have been lost.
	closeFirst := func(_ *util.Config, app *application, _ *http.Server) error { return app.Logger.Close() }
	if err := run(cfg, closeFirst); err == nil || !strings.Contains(err.Error(), "Cannot close the log file") {
		t.Errorf("close error not returned: %v", err)
	}
}
