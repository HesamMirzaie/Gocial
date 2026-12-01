package store

import (
	"context"
	"errors"

	"github.com/HesamMirzaie/Gocial/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgconn"
)

type Follower struct {
	UserID     int64  `json:"user_id"`
	FollowerID int64  `json:"follower_id"`
	CreatedAt  string `json:"created_at"`
}

type FollowerStore struct{ q *sqlc.Queries }

func (s *FollowerStore) Follow(ctx context.Context, actorID, targetID int64) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	err := s.q.Follow(ctx, sqlc.FollowParams{ActorID: actorID, TargetID: targetID})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return err
}

func (s *FollowerStore) Unfollow(ctx context.Context, actorID, targetID int64) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	return s.q.Unfollow(ctx, sqlc.UnfollowParams{ActorID: actorID, TargetID: targetID})
}
