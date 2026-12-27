package tests

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/views"
)

func TestLoadTemplatesAndRender(t *testing.T) {
	t.Chdir("..")
	var v views.View
	if err := v.LoadTemplates("user"); err != nil {
		t.Fatalf("LoadTemplates: %v", err)
	}
	for _, page := range []string{"index.gohtml", "show.gohtml", "signup.gohtml", "users.gohtml"} {
		if v.TemplateCache[page] == nil {
			t.Errorf("%s not loaded", page)
		}
	}
	rec := httptest.NewRecorder()
	td := &views.TemplateData{Flash: "<b>hi</b>"}
	if err := v.Render(rec, httptest.NewRequest(http.MethodGet, "/", nil), "show.gohtml", td); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if body := rec.Body.String(); !strings.Contains(body, "&lt;b&gt;hi&lt;/b&gt;") || strings.Contains(body, "<b>hi</b>") {
		t.Errorf("flash not HTML-escaped: %q", body)
	}
}

func TestRenderUnknownPageIsAnError(t *testing.T) {
	var v views.View
	if err := v.Render(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil), "missing.gohtml", &views.TemplateData{}); err == nil {
		t.Error("Render of an unknown page returned no error")
	}
}

func TestLoadTemplatesReportsBrokenTemplates(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, "templates/broken/page.gohtml", "{{define}}")
	var v views.View
	if err := v.LoadTemplates("broken"); err == nil {
		t.Error("a template that doesn't parse was accepted")
	}
	writeFile(t, "templates/badlayout/page.gohtml", "ok")
	writeFile(t, "templates/layouts/x.gohtml", "{{end}}")
	if err := v.LoadTemplates("badlayout"); err == nil {
		t.Error("a layout that doesn't parse was accepted")
	}
	if err := os.Remove("templates/layouts/x.gohtml"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, "templates/badinclude/page.gohtml", "ok")
	writeFile(t, "templates/badinclude/include/x.gohtml", "{{if}}")
	if err := v.LoadTemplates("badinclude"); err == nil {
		t.Error("an include that doesn't parse was accepted")
	}
}

func TestTemplateDataAddAndAddMap(t *testing.T) {
	var td views.TemplateData
	td.AddMap(map[string]interface{}{"a": 1}, map[string]interface{}{"b": 2, "a": 3})
	td.Add("c", 4)
	if td.Data["a"] != 3 || td.Data["b"] != 2 || td.Data["c"] != 4 {
		t.Errorf("Data = %v", td.Data)
	}
	var fresh views.TemplateData
	fresh.Add("only", true)
	if fresh.Data["only"] != true {
		t.Errorf("Add on empty data: %v", fresh.Data)
	}
}

// writeFile creates path (relative to the working directory) with its parents.
func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
