package tests

import (
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/util"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := ioutil.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func noEnv(string) (string, bool) { return "", false }

func TestInitConfigDefaults(t *testing.T) {
	t.Setenv(util.EnvTLSCertFile, "")
	t.Setenv(util.EnvTLSKeyFile, "")
	t.Setenv(util.EnvSessionSecret, "")
	p := writeConfig(t, `{"app_settings":{"port":8443,"host":"localhost","session_secret":"`+testSecret+`"},"logger_settings":{}}`)
	cfg, err := util.InitConfig(p)
	if err != nil {
		t.Fatalf("InitConfig: %v", err)
	}
	if cfg.TLSEnabled() {
		t.Error("TLS must be off when no certificate is configured")
	}
	if cfg.App.SessionSecret != testSecret {
		t.Error("an empty env var must not clear the file's session secret")
	}
	if cfg.Logger.DumpRequest {
		t.Error("request logging must be off by default")
	}
	if cfg.App.Port != 8443 {
		t.Errorf("port = %d, want 8443", cfg.App.Port)
	}
}

func TestInitConfigEnvOverridesFile(t *testing.T) {
	t.Setenv(util.EnvTLSCertFile, "/run/secrets/cert.pem")
	t.Setenv(util.EnvTLSKeyFile, "/run/secrets/key.pem")
	t.Setenv(util.EnvSessionSecret, testSecret)
	p := writeConfig(t, `{"app_settings":{"tls_cert_file":"a","tls_key_file":"b","session_secret":"short"}}`)
	cfg, err := util.InitConfig(p)
	if err != nil {
		t.Fatalf("InitConfig: %v", err)
	}
	if !cfg.TLSEnabled() || cfg.App.TLSCertFile != "/run/secrets/cert.pem" || cfg.App.TLSKeyFile != "/run/secrets/key.pem" {
		t.Errorf("TLS paths not taken from env: %q %q", cfg.App.TLSCertFile, cfg.App.TLSKeyFile)
	}
	if cfg.App.SessionSecret != testSecret {
		t.Error("session secret not taken from env")
	}
}

func TestInitConfigRejectsBadJSON(t *testing.T) {
	p := writeConfig(t, `{"app_settings":{"port":"8080"}}`)
	if _, err := util.InitConfig(p); err == nil {
		t.Fatal("a string port must be reported, not silently ignored")
	}
}

func TestInitConfigMissingFile(t *testing.T) {
	if _, err := util.InitConfig(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("missing file must be an error")
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name, cert, key, secret string
		wantErr                 string
	}{
		{"plain http", "", "", testSecret, ""},
		{"tls", "c.pem", "k.pem", testSecret, ""},
		{"cert only", "c.pem", "", testSecret, "set together"},
		{"key only", "", "k.pem", testSecret, "set together"},
		{"no secret", "", "", "", "session secret"},
		{"short secret", "", "", testSecret[:31], "session secret"},
		{"long secret", "", "", testSecret + "x", "session secret"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var c util.Config
			c.App.TLSCertFile, c.App.TLSKeyFile, c.App.SessionSecret = tc.cert, tc.key, tc.secret
			err := c.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}
}

func TestApplyEnvLeavesUnsetValues(t *testing.T) {
	var c util.Config
	c.App.TLSCertFile = "file-cert"
	c.ApplyEnv(noEnv)
	if c.App.TLSCertFile != "file-cert" {
		t.Error("unset env var must not clear the file value")
	}
}

func TestInitConfigFileCertWithoutKeyFails(t *testing.T) {
	t.Setenv(util.EnvTLSCertFile, "")
	t.Setenv(util.EnvTLSKeyFile, "")
	t.Setenv(util.EnvSessionSecret, testSecret)
	p := writeConfig(t, `{"app_settings":{"tls_cert_file":"cert.pem"}}`)
	if _, err := util.InitConfig(p); err == nil {
		t.Fatal("a certificate without a key must be rejected")
	}
}
