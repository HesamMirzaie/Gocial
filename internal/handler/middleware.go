package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/HesamMirzaie/Gocial/internal/store"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func (app *application) AuthTokenMiddleware(c *gin.Context) {
	w, r := c.Writer, c.Request
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		app.unauthorizedErrorResponse(w, r, fmt.Errorf("authorization header is missing"))
		c.Abort()
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		app.unauthorizedErrorResponse(w, r, fmt.Errorf("authorization header is malformed"))
		c.Abort()
		return
	}

	token := parts[1]
	jwtToken, err := app.authenticator.ValidateToken(token)
	if err != nil {
		app.unauthorizedErrorResponse(w, r, err)
		c.Abort()
		return
	}

	var subject string
	if jwtToken != nil {
		if claims, ok := jwtToken.Claims.(jwt.MapClaims); ok {
			switch value := claims["sub"].(type) {
			case json.Number:
				subject = value.String()
			case float64:
				subject = strconv.FormatFloat(value, 'f', -1, 64)
			case string:
				subject = value
			}
		}
	}
	userID, err := strconv.ParseInt(subject, 10, 64)
	if err != nil {
		app.unauthorizedErrorResponse(w, r, err)
		c.Abort()
		return
	}

	ctx := r.Context()

	user, err := app.getUser(ctx, userID)
	if err != nil {
		app.unauthorizedErrorResponse(w, r, err)
		c.Abort()
		return
	}

	ctx = context.WithValue(ctx, userCtx, user)
	c.Request = r.WithContext(ctx)
	c.Next()
}

func (app *application) BasicAuthMiddleware(c *gin.Context) {
	w, r := c.Writer, c.Request
	// read the auth header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		app.unauthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is missing"))
		c.Abort()
		return
	}

	// parse it -> get the base64
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Basic" {
		app.unauthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is malformed"))
		c.Abort()
		return
	}

	// decode it
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		app.unauthorizedBasicErrorResponse(w, r, err)
		c.Abort()
		return
	}

	// check the credentials
	username := app.config.Auth.Basic.User
	pass := app.config.Auth.Basic.Pass

	creds := strings.SplitN(string(decoded), ":", 2)
	if len(creds) != 2 || creds[0] != username || creds[1] != pass {
		app.unauthorizedBasicErrorResponse(w, r, fmt.Errorf("invalid credentials"))
		c.Abort()
		return
	}

	c.Next()
}

func (app *application) checkPostOwnership(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		w, r := c.Writer, c.Request
		user := getUserFromContext(r)
		post := getPostFromCtx(r)

		if post.UserID == user.ID {
			c.Next()
			return
		}

		allowed, err := app.checkRolePrecedence(r.Context(), user, requiredRole)
		if err != nil {
			app.internalServerError(w, r, err)
			c.Abort()
			return
		}

		if !allowed {
			app.forbiddenResponse(w, r)
			c.Abort()
			return
		}

		c.Next()
	}
}

func (app *application) checkRolePrecedence(ctx context.Context, user *store.User, roleName string) (bool, error) {
	role, err := app.store.Roles.GetByName(ctx, roleName)
	if err != nil {
		return false, err
	}

	return user.Role.Level >= role.Level, nil
}

func (app *application) getUser(ctx context.Context, userID int64) (*store.User, error) {
	if !app.config.Redis.Enabled {
		return app.store.Users.GetByID(ctx, userID)
	}

	user, err := app.cacheStorage.Users.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		user, err = app.store.Users.GetByID(ctx, userID)
		if err != nil {
			return nil, err
		}

		if err := app.cacheStorage.Users.Set(ctx, user); err != nil {
			return nil, err
		}
	}

	return user, nil
}

func (app *application) RateLimiterMiddleware(c *gin.Context) {
	w, r := c.Writer, c.Request
	if app.config.RateLimiter.Enabled {
		if allow, retryAfter := app.rateLimiter.Allow(c.ClientIP()); !allow {
			app.rateLimitExceededResponse(w, r, retryAfter.String())
			c.Abort()
			return
		}
	}

	c.Next()
}
