package dao

import (
	"context"
	"database/sql"

	"github.com/peixotoleonardo/tiny-url/internal/dto"
)

type LinkDAO struct {
	db *sql.DB
}

const CREATE_LINK_QUERY = "INSERT INTO links (original_url) VALUES ($1) RETURNING id"
const SAVE_SHORT_CODE = "UPDATE links SET short_code=$1 WHERE id=$2"

func NewLinkDAO(db *sql.DB) LinkDAO {
	return LinkDAO{db: db}
}

func (l *LinkDAO) CreateLink(ctx context.Context, dto dto.CreateTinyLinkDTO) (int, error) {
	if err := dto.Validate(); err != nil {
		return 0, err
	}

	tx, err := l.db.BeginTx(ctx, &sql.TxOptions{})

	if err != nil {
		return 0, err
	}

	var id int

	if err := tx.QueryRowContext(ctx, CREATE_LINK_QUERY, dto.URL).Scan(&id); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func (l *LinkDAO) SaveShortCode(ctx context.Context, id int, shortCode string) error {
	if _, err := l.db.ExecContext(ctx, SAVE_SHORT_CODE, shortCode, id); err != nil {
		return err
	}

	return nil
}
