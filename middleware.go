package main

import (
	"net/http"
	"time"

	"github.com/makeict/MESSforMakers/util"
)

func (a *application) loggingHandler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t1 := time.Now()

		// Request logging is a debug aid: off unless logger_settings.dump_request is
		// true, and even then it logs only the request line and redacted headers.
		if a.Logger.DumpRequest {
			a.Logger.Printf("Received request:\n%s", util.RequestSummary(r))
		}

		h.ServeHTTP(w, r)

		t2 := time.Now()

		a.Logger.Printf("[%s] %s %v\n", util.OneLine(r.Method), util.OneLine(r.URL.String()), t2.Sub(t1))
	})
}

func (a *application) recoverPanic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			if err := recover(); err != nil {
				a.Logger.Printf("Panic recovered: %v", err)
				w.Header().Set("Connection", "close")
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		h.ServeHTTP(w, r)
	})
}

func (a *application) securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if a.Config != nil && a.Config.TLSEnabled() {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	})
}
