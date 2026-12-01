package store_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/HesamMirzaie/Gocial/internal/store"
	"os"
	"testing"
	"time"

	"github.com/HesamMirzaie/Gocial/internal/db"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestIntegrationStoreTransactions(t *testing.T) {
	dsn := os.Getenv("GOCIAL_TEST_DB")
	if dsn == "" {
		t.Skip("GOCIAL_TEST_DB is required")
	}
	pool, err := db.New(dsn, 4, "1m")
	require.NoError(t, err)
	defer pool.Close()
	storage := store.NewStorage(pool)
	ctx := context.Background()

	newUser := func() *store.User {
		name := uuid.NewString()
		user := &store.User{Username: name, Email: name + "@example.com"}
		require.NoError(t, user.Password.Set("password"))
		return user
	}

	active := newUser()
	token := uuid.NewString()
	digest := digestToken(token)
	require.NoError(t, storage.Users.CreateAndInvite(ctx, active, digest, time.Hour))
	require.ErrorIs(t, storage.Users.CreateAndInvite(ctx, &store.User{Username: active.Username, Email: newUser().Email, Password: active.Password}, uuid.NewString(), time.Hour), store.ErrDuplicateUsername)
	require.ErrorIs(t, storage.Users.CreateAndInvite(ctx, &store.User{Username: newUser().Username, Email: active.Email, Password: active.Password}, uuid.NewString(), time.Hour), store.ErrDuplicateEmail)

	retry := newUser()
	require.Error(t, storage.Users.CreateAndInvite(ctx, retry, digest, time.Hour))
	expiredToken := uuid.NewString()
	require.NoError(t, storage.Users.CreateAndInvite(ctx, retry, digestToken(expiredToken), -time.Hour))
	require.ErrorIs(t, storage.Users.Activate(ctx, expiredToken), store.ErrNotFound)
	_, err = storage.Users.GetByID(ctx, retry.ID)
	require.ErrorIs(t, err, store.ErrNotFound)
	require.NoError(t, storage.Users.Delete(ctx, retry.ID))

	require.NoError(t, storage.Users.Activate(ctx, token))
	post := &store.Post{UserID: active.ID, Title: "original", Content: "body"}
	require.NoError(t, storage.Posts.Create(ctx, post))
	persisted, err := storage.Posts.GetByID(ctx, post.ID)
	require.NoError(t, err)
	require.Nil(t, persisted.Tags)
	require.NoError(t, storage.Posts.Delete(ctx, post.ID))
	require.ErrorIs(t, storage.Posts.Delete(ctx, post.ID), store.ErrNotFound)

	require.NoError(t, storage.Posts.Create(ctx, post))
	results := make(chan error, 2)
	for _, title := range []string{"first", "second"} {
		go func(title string) {
			candidate := *post
			candidate.Title = title
			results <- storage.Posts.Update(ctx, &candidate)
		}(title)
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, store.ErrNotFound)
}

func digestToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
