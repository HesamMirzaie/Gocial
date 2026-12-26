package config

import (
	"strings"
	"time"
	"unicode"

	"github.com/HesamMirzaie/Gocial/internal/env"
	"github.com/HesamMirzaie/Gocial/internal/ratelimiter"
)

type Config struct {
	TrustedProxies []string
	CORSOrigin     string
	Addr           string
	DB             DBConfig
	Env            string
	APIURL         string
	Mail           MailConfig
	FrontendURL    string
	Auth           AuthConfig
	Redis          RedisConfig
	RateLimiter    ratelimiter.Config
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	Enabled  bool
}

type AuthConfig struct {
	Basic BasicConfig
	Token TokenConfig
}

type TokenConfig struct {
	Secret string
	Expiry time.Duration
	Issuer string
}

type BasicConfig struct {
	User string
	Pass string
}

type MailConfig struct {
	SendGrid  SendGridConfig
	MailTrap  MailTrapConfig
	FromEmail string
	Expiry    time.Duration
}

type MailTrapConfig struct {
	APIKey string
}

type SendGridConfig struct {
	APIKey string
}

type DBConfig struct {
	Addr         string
	MaxOpenConns int
	MaxIdleTime  string
}

func Load() Config {
	return Config{
		TrustedProxies: strings.FieldsFunc(env.GetString("TRUSTED_PROXIES", ""), func(r rune) bool { return r == ',' || unicode.IsSpace(r) }),
		CORSOrigin:     env.GetString("CORS_ALLOWED_ORIGIN", "http://localhost:5173,http://localhost:5174"),
		Addr:           env.GetString("ADDR", ":8080"),
		APIURL:         env.GetString("EXTERNAL_URL", "localhost:8080"),
		FrontendURL:    env.GetString("FRONTEND_URL", "http://localhost:5173"),
		DB: DBConfig{
			Addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5433/socialnetwork?sslmode=disable"),
			MaxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			MaxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		Redis: RedisConfig{
			Addr:     env.GetString("REDIS_ADDR", "localhost:6379"),
			Password: env.GetString("REDIS_PW", ""),
			DB:       env.GetInt("REDIS_DB", 0),
			Enabled:  env.GetBool("REDIS_ENABLED", false),
		},
		Env: env.GetString("ENV", "development"),
		Mail: MailConfig{
			Expiry:    time.Hour * 24 * 3, // 3 days
			FromEmail: env.GetString("FROM_EMAIL", ""),
			SendGrid: SendGridConfig{
				APIKey: env.GetString("SENDGRID_API_KEY", ""),
			},
			MailTrap: MailTrapConfig{
				APIKey: env.GetString("MAILTRAP_API_KEY", ""),
			},
		},
		Auth: AuthConfig{
			Basic: BasicConfig{
				User: env.GetString("AUTH_BASIC_USER", "admin"),
				Pass: env.GetString("AUTH_BASIC_PASS", "admin"),
			},
			Token: TokenConfig{
				Secret: env.GetString("AUTH_TOKEN_SECRET", "example"),
				Expiry: time.Hour * 24 * 3, // 3 days
				Issuer: "gocial",
			},
		},
		RateLimiter: ratelimiter.Config{
			RequestsPerTimeFrame: env.GetInt("RATELIMITER_REQUESTS_COUNT", 20),
			TimeFrame:            time.Second * 5,
			Enabled:              env.GetBool("RATE_LIMITER_ENABLED", true),
		},
	}
}
