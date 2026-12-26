package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
)

// SessionSecretLen is the exact length of the session secret. The session store
// uses the first 32 bytes as its encryption key and ignores the rest, so a
// different length is a configuration mistake. Generate one with
// scripts/gen-dev-secrets.sh or `openssl rand -base64 24`.
const SessionSecretLen = 32

// Environment variables that override the matching settings in config.json.
const (
	EnvTLSCertFile   = "MESS_TLS_CERT_FILE"
	EnvTLSKeyFile    = "MESS_TLS_KEY_FILE"
	EnvSessionSecret = "MESS_SESSION_SECRET"
)

// Config application configuration
type Config struct {
	Database struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Database string `json:"database"`
		Host     string `json:"host"`
		Port     int    `json:"port"`
		SSL      string `json:"sslmode"`
	} `json:"database_settings"`
	Logger struct {
		// DumpRequest turns on per-request debug logging of the request line and
		// headers (credentials redacted, body never logged). Off unless set to true.
		DumpRequest bool `json:"dump_request"`
	} `json:"logger_settings"`
	App struct {
		Host string `json:"host"`
		Port int    `json:"port"`
		// TLSCertFile and TLSKeyFile are paths to a PEM certificate and key. When both
		// are set the server only serves HTTPS. Never commit these files.
		TLSCertFile string `json:"tls_cert_file"`
		TLSKeyFile  string `json:"tls_key_file"`
		// SessionSecret keys the session cookie store. Prefer the environment variable.
		SessionSecret string `json:"session_secret"`
	} `json:"app_settings"`
}

// InitConfig parses the configuration file, applies environment overrides and
// checks the result.
func InitConfig(filePath string) (*Config, error) {
	var config Config
	file, err := ioutil.ReadFile(filePath)
	if err != nil {
		return &config, err
	}
	if err := json.Unmarshal(file, &config); err != nil {
		return &config, fmt.Errorf("parse %s: %v", filePath, err)
	}
	config.ApplyEnv(os.LookupEnv)
	if err := config.Validate(); err != nil {
		return &config, err
	}
	return &config, nil
}

// ApplyEnv overrides settings with any of the MESS_* environment variables that
// are set to a non-empty value.
func (c *Config) ApplyEnv(lookup func(string) (string, bool)) {
	override := func(name string, dst *string) {
		if v, ok := lookup(name); ok && v != "" {
			*dst = v
		}
	}
	override(EnvTLSCertFile, &c.App.TLSCertFile)
	override(EnvTLSKeyFile, &c.App.TLSKeyFile)
	override(EnvSessionSecret, &c.App.SessionSecret)
}

// TLSEnabled reports whether a certificate and key have been configured.
func (c *Config) TLSEnabled() bool {
	return c.App.TLSCertFile != "" && c.App.TLSKeyFile != ""
}

// Validate checks settings the application cannot start without.
func (c *Config) Validate() error {
	if (c.App.TLSCertFile == "") != (c.App.TLSKeyFile == "") {
		return errors.New("tls_cert_file and tls_key_file must be set together")
	}
	if len(c.App.SessionSecret) != SessionSecretLen {
		return fmt.Errorf("session secret must be exactly %d bytes; set %s", SessionSecretLen, EnvSessionSecret)
	}
	return nil
}
