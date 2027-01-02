package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/makeict/MESSforMakers/util"
)

// Main reads the configuration immediately and dies if it can't be read.
// There are no command line flags. Options come from the config.json file, and
// the MESS_* environment variables documented in util/config.go override it.
func main() {
	if err := run("config.json", serve); err != nil {
		//No log files may have been set up yet, so just dump the error to stderr
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run loads the configuration at configPath, builds the application and hands
// the server to start. It returns when start does, or on the first setup error.
func run(configPath string, start func(*util.Config, *application, *http.Server) error) (err error) {
	//Read the configuration and stop if it can't be read or is incomplete.
	config, err := util.InitConfig(configPath)
	if err != nil {
		return fmt.Errorf("Cannot load the configuration: %v", err)
	}

	app, err := newApplication(config)
	if err != nil {
		return fmt.Errorf("Could not create the application: %v", err)
	}
	// A log file that does not close cleanly may have lost lines: report it
	// unless an earlier error is already being returned.
	defer func() {
		if cerr := app.Logger.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("Cannot close the log file: %v", cerr)
		}
	}()

	if err := start(config, app, newServer(config, app)); err != nil {
		app.Logger.Printf("Server stopped: %v", err)
		return err
	}
	return nil
}

// serve listens until the server fails: with TLS when a certificate and key are
// configured, in plain HTTP otherwise.
func serve(config *util.Config, app *application, srv *http.Server) error {
	if config.TLSEnabled() {
		app.Logger.Println("Starting Application with TLS on :" + strconv.Itoa(app.port))
		return srv.ListenAndServeTLS(config.App.TLSCertFile, config.App.TLSKeyFile)
	}
	app.Logger.Println("Starting Application without TLS on :" + strconv.Itoa(app.port) +
		"; set tls_cert_file and tls_key_file unless a TLS proxy fronts it")
	return srv.ListenAndServe()
}

func newServer(config *util.Config, app *application) *http.Server {
	return &http.Server{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
		Addr:         fmt.Sprintf("%s:%d", config.App.Host, config.App.Port),
		ErrorLog:     app.Logger.Logger,
		Handler:      app.Router,
		TLSConfig:    &tls.Config{MinVersion: tls.VersionTLS12},
	}
}
