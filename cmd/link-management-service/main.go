package main

import (
	"database/sql"
	"log/slog"

	"github.com/peixotoleonardo/tiny-url/internal/dao"
	"github.com/peixotoleonardo/tiny-url/internal/handler"
	"github.com/peixotoleonardo/tiny-url/internal/server"
	"github.com/peixotoleonardo/tiny-url/internal/utils"

	_ "github.com/lib/pq"
)

func main() {
	logger := slog.Default().With("service", "link-management-service")

	cfg := server.Config{
		Port: utils.GetEnvIntOrDefault("LINK_MANAGEMENT_PORT", 9001),
	}

	s := server.NewServer(cfg, *logger)

	db, err := sql.Open("postgres", "postgres://link:link@127.0.0.1:5432/tiny-link?sslmode=disable")

	if err != nil {
		panic(err)
	}

	l := handler.LinkHandler{
		DAO: dao.NewLinkDAO(db),
	}

	s.Post("/{$}", l.Create)

	if err := s.Listen(); err != nil {
		panic(err)
	}
}
