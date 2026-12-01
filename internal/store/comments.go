package store

import (
	"context"

	"github.com/HesamMirzaie/Gocial/internal/db/sqlc"
)

type Comment struct {
	ID        int64  `json:"id"`
	PostID    int64  `json:"post_id"`
	UserID    int64  `json:"user_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	User      User   `json:"user"`
}

type CommentStore struct{ q *sqlc.Queries }

func (s *CommentStore) Create(ctx context.Context, c *Comment) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	r, err := s.q.CreateComment(ctx, sqlc.CreateCommentParams{PostID: c.PostID, UserID: c.UserID, Content: c.Content})
	if err != nil {
		return err
	}
	c.ID, c.CreatedAt = r.ID, formatTimestamp(r.CreatedAt)
	return nil
}

func (s *CommentStore) GetByPostID(ctx context.Context, id int64) ([]Comment, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	rows, err := s.q.CommentsByPost(ctx, id)
	if err != nil {
		return nil, err
	}
	comments := make([]Comment, 0, len(rows))
	for _, r := range rows {
		comments = append(comments, Comment{ID: r.ID, PostID: r.PostID, UserID: r.UserID, Content: r.Content,
			CreatedAt: formatTimestamp(r.CreatedAt), User: User{ID: r.UserID, Username: r.Username}})
	}
	return comments, nil
}
