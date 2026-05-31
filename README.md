# ECOM API PROJECT

## Methodologies Supported
- Clean Layered Architecture (Uncle Bob)
    1. Transport (http, grpc)
    2. Service (business logic)
    3. Repository (postgres)
- 12-Factor Pattern


## Links
- [SQLC](https://docs.sqlc.dev/en/stable/tutorials/getting-started-postgresql.html)

## Commands Used
goose command example - goose -s create create_products  sql                       
command used to generate sqlc (Powershell) - docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc generate

## Local Postgres with Docker Compose

This project includes a `docker-compose.yaml` that starts a Postgres database for local development. Credentials are loaded from a `.env` file in the project root.

- Default credentials (in `.env`):

```
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=ecom
```

- Start services:

```bash
docker compose up -d
```

- Stop and remove:

```bash
docker compose down
```

- Postgres connection: host `127.0.0.1`, port `5433` (chose 5433 and not 5432 to prevent errors between container and installed postgres instances for machines), user `postgres`, database `ecom`.

If you prefer not to keep credentials in `.env`, you can override them in your environment or integrate a secrets manager.
