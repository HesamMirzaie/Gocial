package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/HesamMirzaie/Gocial/internal/store"
	"github.com/google/uuid"
)

type invitationStore interface {
	CreateAndInvite(context.Context, *store.User, string, time.Duration) error
}

func Register(ctx context.Context, users invitationStore, username, email, password string, expiry time.Duration) (*store.User, string, error) {
	user := &store.User{Username: username, Email: email, Role: store.Role{Name: "user"}}
	if err := user.Password.Set(password); err != nil {
		return nil, "", err
	}
	token := uuid.NewString()
	hash := sha256.Sum256([]byte(token))
	if err := users.CreateAndInvite(ctx, user, hex.EncodeToString(hash[:]), expiry); err != nil {
		return nil, "", err
	}
	return user, token, nil
}
