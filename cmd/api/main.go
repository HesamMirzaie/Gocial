package main

import (
	"expvar"
	"log"
	"runtime"

	"github.com/HesamMirzaie/Gocial/internal/auth"
	"github.com/HesamMirzaie/Gocial/internal/config"
	"github.com/HesamMirzaie/Gocial/internal/db"
	"github.com/HesamMirzaie/Gocial/internal/handler"
	"github.com/HesamMirzaie/Gocial/internal/mailer"
	"github.com/HesamMirzaie/Gocial/internal/ratelimiter"
	"github.com/HesamMirzaie/Gocial/internal/store"
	"github.com/HesamMirzaie/Gocial/internal/store/cache"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

const version = "1.1.0"

//	@title			Gocial API
//	@description	API for Gocial, a social network for gophers
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	API Support
//	@contact.url	http://www.swagger.io/support
//	@contact.email	support@swagger.io

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath					/v1
//
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description
func main() {
	if err := start(); err != nil {
		log.Fatal(err)
	}
}

func start() error {
	cfg := config.Load()

	// Logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	// Main Database
	db, err := db.New(
		cfg.DB.Addr,
		cfg.DB.MaxOpenConns,
		cfg.DB.MaxIdleTime,
	)
	if err != nil {
		return err
	}

	defer db.Close()
	logger.Info("database connection pool established")

	// Cache
	var rdb *redis.Client
	if cfg.Redis.Enabled {
		rdb = cache.NewRedisClient(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
		logger.Info("redis cache connection established")

		defer rdb.Close()
	}

	// Rate limiter
	rateLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.RateLimiter.RequestsPerTimeFrame,
		cfg.RateLimiter.TimeFrame,
	)

	// Mailer
	// mailer := mailer.NewSendgrid(cfg.Mail.SendGrid.APIKey, cfg.Mail.FromEmail)
	mailtrap, err := mailer.NewMailTrapClient(cfg.Mail.MailTrap.APIKey, cfg.Mail.FromEmail)
	if err != nil {
		return err
	}

	// Authenticator
	jwtAuthenticator := auth.NewJWTAuthenticator(
		cfg.Auth.Token.Secret,
		cfg.Auth.Token.Issuer,
		cfg.Auth.Token.Issuer,
	)

	store := store.NewStorage(db)
	cacheStorage := cache.NewRedisStorage(rdb)

	app := handler.New(cfg, version, store, cacheStorage, logger, mailtrap, jwtAuthenticator, rateLimiter)

	// Metrics collected
	expvar.NewString("version").Set(version)
	expvar.Publish("database", expvar.Func(func() any {
		return map[string]int32{"total_connections": db.Stat().TotalConns(), "idle_connections": db.Stat().IdleConns(), "acquired_connections": db.Stat().AcquiredConns()}
	}))
	expvar.Publish("goroutines", expvar.Func(func() any {
		return runtime.NumGoroutine()
	}))

	mux, err := app.Mount()
	if err != nil {
		return err
	}
	return run(mux, cfg, logger)
}
