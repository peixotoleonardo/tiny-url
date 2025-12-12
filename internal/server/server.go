package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

type (
	Handler func(w http.ResponseWriter, r *http.Request)

	Interface interface {
		Listen() error
		Post(string, Handler)
	}

	server struct {
		Logger slog.Logger
		Server http.Server
		mux    *http.ServeMux
	}
)

func NewServer(config Config, log slog.Logger) Interface {
	mux := http.NewServeMux()

	return &server{
		Logger: log,
		Server: http.Server{
			Addr:    config.Addr(),
			Handler: mux,
		},
		mux: mux,
	}
}

func (s *server) Listen() (err error) {
	go func() {
		if err = s.Server.ListenAndServe(); err != nil {
			s.Logger.Error("there was an error to starting server", "error", err)

			return
		}
	}()

	sc := make(chan os.Signal, 1)

	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)

	<-sc

	s.Logger.Info("shutting down")

	err = s.Server.Shutdown(context.Background())

	return
}

func (s *server) Post(path string, handler Handler) {
	s.mux.HandleFunc(fmt.Sprintf("POST %s", path), log(s.Logger, handler))
}

func (s *server) Get(path string, handler Handler) {
	s.mux.HandleFunc(fmt.Sprintf("GET %s", path), log(s.Logger, handler))
}

func (s *server) Delete(path string, handler Handler) {
	s.mux.HandleFunc(fmt.Sprintf("DELETE %s", path), log(s.Logger, handler))
}

func (s *server) Put(path string, handler Handler) {
	s.mux.HandleFunc(fmt.Sprintf("PUT %s", path), log(s.Logger, handler))
}
