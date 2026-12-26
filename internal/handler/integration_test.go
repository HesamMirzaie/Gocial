package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/HesamMirzaie/Gocial/internal/auth"
	"github.com/HesamMirzaie/Gocial/internal/config"
	"github.com/HesamMirzaie/Gocial/internal/db"
	"github.com/HesamMirzaie/Gocial/internal/store"
	"github.com/HesamMirzaie/Gocial/internal/store/cache"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type testMailer struct{}

func (testMailer) Send(string, string, string, any, bool) (int, error) { return 200, nil }

func TestIntegrationRegistrationToFeed(t *testing.T) {
	dsn := os.Getenv("GOCIAL_TEST_DB")
	if dsn == "" {
		t.Skip("GOCIAL_TEST_DB is required")
	}
	pool, err := db.New(dsn, 4, "1m")
	require.NoError(t, err)
	defer pool.Close()
	ctx := context.Background()
	storage := store.NewStorage(pool)
	var testUserIDs []int64
	defer func() {
		for _, userID := range testUserIDs {
			if _, err := pool.Exec(ctx, "DELETE FROM comments WHERE user_id = $1", userID); err != nil {
				t.Errorf("clean up test comments for user %d: %v", userID, err)
			}
			if _, err := pool.Exec(ctx, "DELETE FROM posts WHERE user_id = $1", userID); err != nil {
				t.Errorf("clean up test posts for user %d: %v", userID, err)
			}
			if err := storage.Users.Delete(ctx, userID); err != nil {
				t.Errorf("clean up test user %d: %v", userID, err)
			}
		}
	}()
	tokens := auth.NewJWTAuthenticator("test-signing-key", "gocial", "gocial")
	cfg := config.Load()
	cfg.Auth.Token.Issuer = "gocial"
	cfg.RateLimiter.Enabled = false
	cfg.Redis.Enabled = false
	cfg.CORSOrigin = "http://localhost:5173"
	app := New(cfg, "test", storage, cache.Storage{}, zap.NewNop().Sugar(), testMailer{}, tokens, nil)
	router, err := app.Mount()
	require.NoError(t, err)

	request := func(method, path, token, body string, status int, data any) {
		t.Helper()
		req := httptest.NewRequest(method, "/v1"+path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rr := executeRequest(req, router)
		require.Equal(t, status, rr.Code, rr.Body.String())
		if data != nil {
			var envelope struct{ Data json.RawMessage }
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &envelope))
			require.NoError(t, json.Unmarshal(envelope.Data, data))
		}
	}

	register := func() (int64, string) {
		t.Helper()
		name := uuid.NewString()
		payload := fmt.Sprintf(`{"username":%q,"email":%q,"password":"password"}`, name, name+"@example.com")
		var invited UserWithToken
		request(http.MethodPost, "/authentication/user", "", payload, 201, &invited)
		testUserIDs = append(testUserIDs, invited.ID)
		request(http.MethodPost, "/authentication/user", "", payload, 400, nil)
		request(http.MethodPut, "/users/activate/"+invited.Token, "", "", 204, nil)
		request(http.MethodPut, "/users/activate/"+invited.Token, "", "", 404, nil)
		var token string
		request(http.MethodPost, "/authentication/token", "", fmt.Sprintf(`{"email":%q,"password":"password"}`, strings.ToUpper(name)+"@example.com"), 201, &token)
		return invited.ID, token
	}

	actor, actorToken := register()
	target, targetToken := register()
	request(http.MethodGet, "/users/feed", "", "", 401, nil)
	request(http.MethodGet, "/users/feed", "invalid", "", 401, nil)
	request(http.MethodGet, "/users/feed?limit=bogus", actorToken, "", 400, nil)
	request(http.MethodGet, "/users/feed?since=bogus", actorToken, "", 400, nil)
	request(http.MethodPost, "/posts/", actorToken, `{"title":"own","content":"test","unrecognized":true}`, 400, nil)
	var own, followed store.Post
	request(http.MethodPost, "/posts/", actorToken, `{"title":"own","content":"test","tags":["tag"]}`, 201, &own)
	request(http.MethodPost, "/posts", targetToken, `{"title":"followed","content":"test"}`, 201, &followed)
	ownPath := fmt.Sprintf("/posts/%d", own.ID)
	request(http.MethodGet, ownPath+"/", actorToken, "", 200, nil)
	request(http.MethodPatch, ownPath, targetToken, `{"title":"forbidden"}`, 403, nil)
	request(http.MethodPatch, ownPath+"/", actorToken, `{"title":"modified"}`, 200, nil)
	stale := own
	require.ErrorIs(t, storage.Posts.Update(ctx, &stale), store.ErrNotFound)
	request(http.MethodDelete, ownPath, targetToken, "", 403, nil)
	comment := &store.Comment{PostID: own.ID, UserID: actor, Content: "hello"}
	require.NoError(t, storage.Comments.Create(ctx, comment))

	var feed []store.PostWithMetadata
	request(http.MethodGet, "/users/feed", actorToken, "", 200, &feed)
	require.Len(t, feed, 1)
	require.Equal(t, own.ID, feed[0].ID)
	relation := fmt.Sprintf("/users/%d", target)
	request(http.MethodPut, relation+"/follow", actorToken, "", 204, nil)
	request(http.MethodPut, relation+"/follow", actorToken, "", 409, nil)
	require.Error(t, storage.Followers.Follow(ctx, actor, -1))
	request(http.MethodGet, "/users/feed?sort=asc", actorToken, "", 200, &feed)
	require.Len(t, feed, 2)
	require.Equal(t, own.ID, feed[0].ID)
	require.Equal(t, 1, feed[0].CommentsCount)
	require.Equal(t, followed.ID, feed[1].ID)
	request(http.MethodGet, "/users/feed?tags=tag&search=modified&since=2000-01-01T00:00:00Z", actorToken, "", 200, &feed)
	require.Len(t, feed, 1)
	require.Equal(t, own.ID, feed[0].ID)
	request(http.MethodGet, "/users/feed?until=2000-01-01T00:00:00Z", actorToken, "", 200, &feed)
	require.Empty(t, feed)
	request(http.MethodPut, relation+"/unfollow", actorToken, "", 204, nil)
	request(http.MethodGet, "/users/feed", actorToken, "", 200, &feed)
	require.Len(t, feed, 1)
	require.Equal(t, own.ID, feed[0].ID)

	for _, tc := range []struct {
		issuer, audience string
		expiry           time.Time
		code             int
	}{
		{"gophersocial", "gophersocial", time.Now().Add(time.Hour), 200},
		{"gocial", "gophersocial", time.Now().Add(time.Hour), 401},
		{"gocial", "gocial", time.Now().Add(-time.Hour), 401},
	} {
		token, err := tokens.GenerateToken(jwt.MapClaims{"iss": tc.issuer, "aud": tc.audience, "exp": tc.expiry.Unix(), "sub": actor})
		require.NoError(t, err)
		request(http.MethodGet, "/users/feed", token, "", tc.code, nil)
	}
	request(http.MethodGet, "/swagger/doc.json", "", "", 200, nil)
	request(http.MethodGet, "/swagger/index.html", "", "", 200, nil)
	corsReq := httptest.NewRequest(http.MethodOptions, "/v1"+ownPath, nil)
	corsReq.Header.Set("Origin", "http://localhost:5173")
	corsReq.Header.Set("Access-Control-Request-Method", "PATCH")
	corsRes := executeRequest(corsReq, router)
	require.Equal(t, 204, corsRes.Code)
	require.Contains(t, corsRes.Header().Get("Access-Control-Allow-Methods"), "PATCH")
	roleToken := func(role string) string {
		t.Helper()
		name := uuid.NewString()
		user := &store.User{Username: name, Email: name + "@example.com", Role: store.Role{Name: role}}
		require.NoError(t, user.Password.Set("password"))
		invite := uuid.NewString()
		hash := sha256.Sum256([]byte(invite))
		require.NoError(t, storage.Users.CreateAndInvite(ctx, user, hex.EncodeToString(hash[:]), time.Hour))
		testUserIDs = append(testUserIDs, user.ID)
		require.NoError(t, storage.Users.Activate(ctx, invite))
		token, err := tokens.GenerateToken(jwt.MapClaims{"iss": "gocial", "aud": "gocial", "exp": time.Now().Add(time.Hour).Unix(), "sub": user.ID})
		require.NoError(t, err)
		return token
	}
	moderator := roleToken("moderator")
	admin := roleToken("admin")
	request(http.MethodPatch, ownPath, moderator, `{"title":"moderated"}`, 200, nil)
	request(http.MethodDelete, ownPath, moderator, "", 403, nil)
	request(http.MethodDelete, fmt.Sprintf("/posts/%d", followed.ID), admin, "", 204, nil)

	request(http.MethodDelete, ownPath+"/", actorToken, "", 204, nil)
}
