package handler

import (
	"expvar"
	"net/http"
	"strings"
	"time"

	"github.com/HesamMirzaie/Gocial/docs"
	"github.com/HesamMirzaie/Gocial/internal/auth"
	"github.com/HesamMirzaie/Gocial/internal/config"
	"github.com/HesamMirzaie/Gocial/internal/mailer"
	"github.com/HesamMirzaie/Gocial/internal/middleware"
	"github.com/HesamMirzaie/Gocial/internal/ratelimiter"
	"github.com/HesamMirzaie/Gocial/internal/store"
	"github.com/HesamMirzaie/Gocial/internal/store/cache"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

type application struct {
	config        config.Config
	version       string
	store         store.Storage
	cacheStorage  cache.Storage
	logger        *zap.SugaredLogger
	mailer        mailer.Client
	authenticator auth.Authenticator
	rateLimiter   ratelimiter.Limiter
}

func New(cfg config.Config, version string, storage store.Storage, caching cache.Storage, logger *zap.SugaredLogger, mail mailer.Client, tokens auth.Authenticator, limiter ratelimiter.Limiter) *application {
	return &application{config: cfg, version: version, store: storage, cacheStorage: caching, logger: logger, mailer: mail, authenticator: tokens, rateLimiter: limiter}
}

func (app *application) Mount() (http.Handler, error) {
	router := gin.New()
	router.RedirectTrailingSlash = false
	if err := router.SetTrustedProxies(app.config.TrustedProxies); err != nil {
		return nil, err
	}

	router.Use(middleware.RequestID(), middleware.Log(app.logger), gin.Recovery())
	if app.config.CORSOrigin != "" {
		router.Use(cors.New(cors.Config{
			AllowOrigins:  strings.Split(app.config.CORSOrigin, ","),
			AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:  []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
			ExposeHeaders: []string{"Link"}, MaxAge: 300 * time.Second,
		}))
	}
	if app.config.RateLimiter.Enabled {
		router.Use(app.RateLimiterMiddleware)
	}
	router.Use(middleware.Timeout(60 * time.Second))

	docs.SwaggerInfo.Version = app.version
	docs.SwaggerInfo.Host = app.config.APIURL
	docs.SwaggerInfo.BasePath = "/v1"

	v1 := router.Group("/v1")
	v1.GET("/health", app.healthCheckHandler)
	v1.GET("/debug/vars", app.BasicAuthMiddleware, gin.WrapH(expvar.Handler()))
	v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/v1/swagger/doc.json")))
	v1.POST("/authentication/user", app.registerUserHandler)
	v1.POST("/authentication/token", app.createTokenHandler)
	v1.PUT("/users/activate/:token", app.activateUserHandler)

	users := v1.Group("/users", app.AuthTokenMiddleware)
	users.GET("/feed", app.getUserFeedHandler)
	users.GET("/feed/", app.getUserFeedHandler)
	users.GET("/:userID", app.getUserHandler)
	users.GET("/:userID/", app.getUserHandler)
	users.PUT("/:userID/follow", app.followUserHandler)
	users.PUT("/:userID/unfollow", app.unfollowUserHandler)

	posts := v1.Group("/posts", app.AuthTokenMiddleware)
	posts.POST("", app.createPostHandler)
	posts.POST("/", app.createPostHandler)
	post := posts.Group("/:postID", app.postsContextMiddleware)
	for _, suffix := range []string{"", "/"} {
		post.GET(suffix, app.getPostHandler)
		post.PATCH(suffix, app.checkPostOwnership("moderator"), app.updatePostHandler)
		post.DELETE(suffix, app.checkPostOwnership("admin"), app.deletePostHandler)
	}
	return router, nil
}
