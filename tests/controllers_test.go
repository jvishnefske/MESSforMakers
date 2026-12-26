package tests

import (
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golangcollege/sessions"

	"github.com/makeict/MESSforMakers/controllers"
	"github.com/makeict/MESSforMakers/util"
	"github.com/makeict/MESSforMakers/views"
)

func TestUserPathIsRootRelative(t *testing.T) {
	if got := controllers.UserPath(42); got != "/user/42" {
		t.Errorf("UserPath(42) = %q", got)
	}
}

func TestDefaultDataUsesRootRelativeLinks(t *testing.T) {
	cfg := &util.Config{}
	cfg.App.Host, cfg.App.Port = "example.org", 8080
	c := controllers.Controller{
		AppConfig: cfg,
		Logger:    &util.Logger{Logger: log.New(ioutil.Discard, "", 0)},
		Session:   sessions.New([]byte(testSecret)),
	}

	var td *views.TemplateData
	h := c.Session.Enable(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		td, err = c.DefaultData(r)
		if err != nil {
			t.Errorf("DefaultData: %v", err)
		}
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "https://example.org/", nil))

	if td == nil {
		t.Fatal("handler did not run")
	}
	if td.Root != "/" {
		t.Errorf("Root = %q, want a root-relative \"/\"", td.Root)
	}
}

func TestErrorHandlers(t *testing.T) {
	for _, tc := range []struct {
		h    http.HandlerFunc
		code int
	}{{controllers.NotFound, http.StatusNotFound}, {controllers.MethodNotAllowed, http.StatusMethodNotAllowed}} {
		rec := httptest.NewRecorder()
		tc.h(rec, httptest.NewRequest("GET", "/nope", nil))
		if rec.Code != tc.code {
			t.Errorf("status = %d, want %d", rec.Code, tc.code)
		}
	}
}
