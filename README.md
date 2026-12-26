# Gocial

Gocial is a Go social API with a React account activation page. Gin serves the `/v1` endpoints, sqlc generates query methods from PostgreSQL SQL, and pgxpool manages connections. Redis user caching is optional.

## Local development

Use Go 1.22 or newer, PostgreSQL, and the golang-migrate CLI with PostgreSQL support. Docker Compose can start PostgreSQL and Redis.

```sh
cp .env.example .env
docker compose up -d db redis
make migrate-up
make run
```

The API listens on port 8080. Swagger UI is available at [localhost:8080/v1/swagger/index.html](http://localhost:8080/v1/swagger/index.html). Start the activation page with `npm ci` and `npm run dev` in `web`. Set `VITE_API_URL` if the API is hosted elsewhere.

| Variable | Default or purpose |
| --- | --- |
| `DB_ADDR` | `postgres://admin:adminpassword@localhost:5433/socialnetwork?sslmode=disable` |
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST_PORT` | Docker PostgreSQL settings; defaults are `socialnetwork`, `admin`, `adminpassword`, and `5433` |
| `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_TIME` | Pool size 30 and idle lifetime 15 minutes |
| `ADDR`, `EXTERNAL_URL` | Listen address and Swagger host |
| `FRONTEND_URL`, `CORS_ALLOWED_ORIGIN` | Activation-link base URL and comma-separated browser origins |
| `TRUSTED_PROXIES` | Comma-separated proxy IPs or CIDRs. Empty by default |
| `AUTH_TOKEN_SECRET`, `AUTH_BASIC_USER`, `AUTH_BASIC_PASS` | Signing secret and debug endpoint credentials |
| `FROM_EMAIL`, `MAILTRAP_API_KEY` | Sender address and Mailtrap credentials for registration |
| `REDIS_ENABLED`, `REDIS_ADDR`, `REDIS_PW`, `REDIS_DB` | Optional Redis settings |

### Mailtrap email setup

Registration sends email through Mailtrap SMTP. Create a Mailtrap account and copy an SMTP/API token from **Email Sending → Sending Domains** (or your Mailtrap SMTP integration), then set these values in `.env`:

```dotenv
FROM_EMAIL=verified-sender@your-domain.example
MAILTRAP_API_KEY=your-mailtrap-api-token
```

Start the API through `make run` so the `.env` values are exported to the Go process:

```sh
make run
```

The application connects to `live.smtp.mailtrap.io:587` with username `api` and the value of `MAILTRAP_API_KEY` as the password.

pgxpool manages idle connections through `DB_MAX_IDLE_TIME`. Remove `DB_MAX_IDLE_CONNS` from deployment configuration. Keep the existing JWT signing secret during the upgrade so unexpired tokens issued by GopherSocial continue to work. Gocial issues new tokens with `gocial` as issuer and audience. Existing migrations and the `socialnetwork` database support in-place upgrades.

## Queries and tests

Edit named SQL statements in `internal/db/queries`. Run `make sqlc` with sqlc **1.31.1** and include changes in `internal/db/sqlc` with your patch. Run `make sqlc-check` to check that generated code matches its inputs, and `make gen-docs` after editing Swagger annotations.

Run `make test` or `make build` for the Go checks. To exercise PostgreSQL and the HTTP workflow, apply existing migrations to a disposable database and run `make test-integration` with `GOCIAL_TEST_DB` set to its connection string. `make seed` populates a development database.
