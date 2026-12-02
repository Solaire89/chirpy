# chirpy

## Description:
Chirpy is a RESTful API for a social media server messaging platform built with Go and PostgreSQL. 

## Key features:
- JWT Authentication
- Refresh tokens
- Webhook handling
- Database migrations via Goose

## Prerequisites:
Before installing chirpy, make sure you have the following installed:
- [Go](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)

## Installing chirpy:
1. Run the command `go install github.com/Solaire89/chirpy` to install the repo.
2. Verify (or set up) that your Go bin directory is on your PATH.
3. Confirm the program works by running chirpy from any directory.

### Environment Variables

Copy the example environment file and fill in your values:

\`\`\`bash
cp .env.example .env
\`\`\`

| Variable | Description | Default / Example |
| :--- | :--- | :--- |
| `PORT` | Port the server listens on | `8080` |
| `DB_URL` | PostgreSQL connection string | `postgres://user:pass@localhost:5432/db` |
| `JWT_SECRET` | Secret key for signing auth tokens | Any string |
| `POLKA_KEY` | API key for webhook validation | Any string |

## Goose
1. Install goose using the command `go install github.com/pressly/goose/v3/cmd/goose@latest`
2. After installing goose, navigate to chirpy/sql/schema.
3. Migrate up the servers using the command `goose postgress "postgres://<username>:<password>@localhost:5432/chirpy" up` 