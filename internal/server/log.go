package server

import (
	"log/slog"
	"net/http"
)

func log(log slog.Logger, handler Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("receive a request", "method", r.Method, "uri", r.RequestURI)

		handler(w, r)
	}
}
