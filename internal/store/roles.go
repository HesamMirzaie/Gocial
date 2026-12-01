package store

import (
	"context"

	"github.com/HesamMirzaie/Gocial/internal/db/sqlc"
)

type Role struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       int    `json:"level"`
}

type RoleStore struct{ q *sqlc.Queries }

func (s *RoleStore) GetByName(ctx context.Context, name string) (*Role, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	r, err := s.q.RoleByName(ctx, name)
	if err != nil {
		return nil, notFound(err)
	}
	return &Role{ID: r.ID, Name: r.Name, Level: int(r.Level), Description: r.Description.String}, nil
}
