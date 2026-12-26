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
	//Read the configuration and die if it can't be read or is incomplete.
	config, err := util.InitConfig("config.json")
	if err != nil {
		//No log files have been set up yet, so just dump the error to stderr
		fmt.Fprintf(os.Stderr, "Cannot load the configuration: %v\n", err)
		os.Exit(1)
	}

	app, err := newApplication(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not create the application: %v\n", err)
		os.Exit(1)
	}
	defer app.Logger.Close()

	srv := newServer(config, app)

	if config.TLSEnabled() {
		app.Logger.Println("Starting Application with TLS on :" + strconv.Itoa(app.port))
		app.Logger.Fatal(srv.ListenAndServeTLS(config.App.TLSCertFile, config.App.TLSKeyFile))
	}
	app.Logger.Println("Starting Application without TLS on :" + strconv.Itoa(app.port) +
		"; set tls_cert_file and tls_key_file unless a TLS proxy fronts it")
	app.Logger.Fatal(srv.ListenAndServe())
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
