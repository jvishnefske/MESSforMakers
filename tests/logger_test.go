package tests

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/util"
)

func TestNewLoggerWritesToGivenFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "app.log")
	l, err := util.NewLogger(p, true, util.INFO)
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	l.Info("hello from test")
	l.Debug("hidden at INFO")
	l.Close()

	b, err := ioutil.ReadFile(p)
	if err != nil {
		t.Fatalf("log file not created at the given path: %v", err)
	}
	if !strings.Contains(string(b), "hello from test") || strings.Contains(string(b), "hidden at INFO") {
		t.Errorf("log content = %q", b)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0077 != 0 {
		t.Errorf("log file mode %v is readable by others", st.Mode().Perm())
	}
	if !l.DumpRequest {
		t.Error("dump flag not kept")
	}
}

func TestNewLoggerRejectsUnknownLevel(t *testing.T) {
	l, err := util.NewLogger(filepath.Join(t.TempDir(), "app.log"), false, 7)
	if err == nil {
		t.Error("unknown level accepted")
	}
	if l != nil {
		l.Close()
	}
}
