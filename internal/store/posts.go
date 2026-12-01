package store

import (
	"context"

	"github.com/HesamMirzaie/Gocial/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type Post struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Title     string    `json:"title"`
	UserID    int64     `json:"user_id"`
	Tags      []string  `json:"tags"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
	Version   int       `json:"version"`
	Comments  []Comment `json:"comments"`
	User      User      `json:"user"`
}

type PostWithMetadata struct {
	Post
	CommentsCount int `json:"comments_count"`
}

type PostStore struct{ q *sqlc.Queries }

func (s *PostStore) Create(ctx context.Context, p *Post) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	row, err := s.q.CreatePost(ctx, sqlc.CreatePostParams{Title: p.Title, Content: p.Content, UserID: p.UserID, Tags: p.Tags})
	if err != nil {
		return err
	}
	p.ID, p.CreatedAt, p.UpdatedAt = row.ID, formatTimestamp(row.CreatedAt), formatTimestamp(row.UpdatedAt)
	return nil
}

func (s *PostStore) GetByID(ctx context.Context, id int64) (*Post, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	r, err := s.q.GetPost(ctx, id)
	if err != nil {
		return nil, notFound(err)
	}
	return &Post{ID: r.ID, UserID: r.UserID, Title: r.Title, Content: r.Content, CreatedAt: formatTimestamp(r.CreatedAt), UpdatedAt: formatTimestamp(r.UpdatedAt), Tags: r.Tags, Version: int(r.Version)}, nil
}

func (s *PostStore) Delete(ctx context.Context, id int64) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	n, err := s.q.DeletePost(ctx, id)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (s *PostStore) Update(ctx context.Context, p *Post) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	v, err := s.q.UpdatePost(ctx, sqlc.UpdatePostParams{ID: p.ID, Title: p.Title, Content: p.Content, ExpectedVersion: int32(p.Version)})
	if err != nil {
		return notFound(err)
	}
	p.Version = int(v)
	return nil
}

func (s *PostStore) GetUserFeed(ctx context.Context, userID int64, f PaginatedFeedQuery) ([]PostWithMetadata, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	tags := f.Tags
	if tags == nil {
		tags = []string{}
	}
	rows, err := s.q.UserFeed(ctx, sqlc.UserFeedParams{
		ViewerID: userID, Search: f.Search, Tags: tags, Ascending: f.Sort == "asc", PageSize: int64(f.Limit), PageOffset: int64(f.Offset),
		Since: pgtype.Timestamptz{Time: f.Since, Valid: !f.Since.IsZero()},
		Until: pgtype.Timestamptz{Time: f.Until, Valid: !f.Until.IsZero()},
	})
	if err != nil {
		return nil, err
	}
	var feed []PostWithMetadata
	for _, r := range rows {
		feed = append(feed, PostWithMetadata{Post: Post{
			ID: r.ID, UserID: r.UserID, Title: r.Title, Content: r.Content, CreatedAt: formatTimestamp(r.CreatedAt),
			Tags: r.Tags, Version: int(r.Version), User: User{Username: r.Username},
		}, CommentsCount: int(r.CommentsCount)})
	}
	return feed, nil
}
