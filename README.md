<div align="center">

# Gameroo

**Every game you played, when you finished it and what you thought of it.**

[Quick start](#quick-start) · [Docker guide](docs/docker.md) · [Development](docs/development.md)

</div>

![Dashboard](docs/images/dash.png)

A web app for my gaming history. It replaces the spreadsheet I have kept since 2011.
Built with Go, PostgreSQL, Redis and a Vue client.

## Quick Start

### Requirements

- Go >= 1.27
- Node >= 22.12 and pnpm
- PostgreSQL
- Redis
- Docker, for the optional observability stack (`COMPOSE_PROFILES=observability` in `.env`)

### Configure

Create the configuration files from their examples and edit them:

- `./.env.example` -> `./.env`
- `./client/.env.example` -> `./client/.env` (optional, defaults work for local dev)

Set `SEED_ROOT_PASSWORD` in `./.env`. Without it, the seeders do not create the root user, and you cannot log in.

### Run

Run the migrations and seeders, then start the server and the client:

```sh
make migrate-up
make seed
make run
cd client && pnpm install && pnpm run dev
```

By default, the app is available at http://localhost:3030, and the API health check at http://localhost:8080/health.
Log in with the root user from `.env` (`SEED_ROOT_USER` and `SEED_ROOT_PASSWORD`).
Sign up is off by default. Set `APP_ALLOW_SIGNUP=true` to turn it on.

## Docs

- [docs/development.md](./docs/development.md) - database, adding a resource, config, tests, linting and releases
- [docs/docker.md](./docs/docker.md) - run the app with Docker, also behind a reverse proxy
