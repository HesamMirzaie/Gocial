package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/HesamMirzaie/Gocial/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrDuplicateEmail    = errors.New("a user with that email already exists")
	ErrDuplicateUsername = errors.New("a user with that username already exists")
)

type User struct {
	ID        int64    `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Password  password `json:"-"`
	CreatedAt string   `json:"created_at"`
	IsActive  bool     `json:"is_active"`
	RoleID    int64    `json:"role_id"`
	Role      Role     `json:"role"`
}

type password struct {
	text *string
	hash []byte
}

func (p *password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	p.text = &text
	p.hash = hash

	return nil
}

func (p *password) Compare(text string) error {
	return bcrypt.CompareHashAndPassword(p.hash, []byte(text))
}

func invitationHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

type UserStore struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func (s *UserStore) Create(ctx context.Context, tx pgx.Tx, u *User) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	return createUser(ctx, s.q.WithTx(tx), u)
}

func createUser(ctx context.Context, q *sqlc.Queries, u *User) error {
	role := u.Role.Name
	if role == "" {
		role = "user"
	}
	r, err := q.CreateUser(ctx, sqlc.CreateUserParams{Username: u.Username, Email: u.Email, Password: u.Password.hash, RoleName: role})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return ErrDuplicateEmail
		case "users_username_key":
			return ErrDuplicateUsername
		}
	}
	if err != nil {
		return err
	}
	u.ID, u.CreatedAt = r.ID, formatTimestamp(r.CreatedAt)
	return nil
}

func (s *UserStore) GetByID(ctx context.Context, id int64) (*User, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	r, err := s.q.ActiveUserByID(ctx, id)
	if err != nil {
		return nil, notFound(err)
	}
	return &User{ID: r.ID, Username: r.Username, Email: r.Email, Password: password{hash: r.Password},
		CreatedAt: formatTimestamp(r.CreatedAt), Role: Role{ID: r.RoleID, Name: r.Name, Level: int(r.Level), Description: r.Description.String}}, nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*User, error) {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	r, err := s.q.ActiveUserByEmail(ctx, email)
	if err != nil {
		return nil, notFound(err)
	}
	return &User{ID: r.ID, Username: r.Username, Email: r.Email, Password: password{hash: r.Password}, CreatedAt: formatTimestamp(r.CreatedAt)}, nil
}

func (s *UserStore) withQueriesTx(ctx context.Context, fn func(context.Context, *sqlc.Queries) error) error {
	ctx, cancel := queryContext(ctx)
	defer cancel()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), QueryTimeoutDuration)
		defer stop()
		_ = tx.Rollback(cleanup)
	}()
	if err := fn(ctx, s.q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *UserStore) CreateAndInvite(ctx context.Context, u *User, token string, exp time.Duration) error {
	return s.withQueriesTx(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		if err := createUser(ctx, q, u); err != nil {
			return err
		}
		return q.CreateInvitation(ctx, sqlc.CreateInvitationParams{UserID: u.ID, Token: []byte(token), Expiry: pgtype.Timestamptz{Time: time.Now().Add(exp), Valid: true}})
	})
}

func (s *UserStore) Activate(ctx context.Context, token string) error {
	return s.withQueriesTx(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		id, err := q.ConsumeInvitation(ctx, []byte(invitationHash(token)))
		if err != nil {
			return notFound(err)
		}
		n, err := q.SetUserActive(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return q.DeleteUserInvitations(ctx, id)
	})
}

func (s *UserStore) Delete(ctx context.Context, id int64) error {
	return s.withQueriesTx(ctx, func(ctx context.Context, q *sqlc.Queries) error {
		if err := q.DeleteUser(ctx, id); err != nil {
			return err
		}
		return q.DeleteUserInvitations(ctx, id)
	})
}
