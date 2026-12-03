# stockpot

## Local Development

### Prerequisites

- Go
- Docker (for Postgres)
- Node.js and npm (for the frontend)

### Setup

Copy the example environment file and adjust values as needed:

```sh
cp .env.local .env
```

Install frontend dependencies:

```sh
npm install
```

### Running

```sh
make dev
```

This starts Postgres in Docker, runs migrations, and starts the API on
`localhost:8080` and the frontend on `localhost:5173`. The Vite dev server
proxies `/api` to the API, matching the production nginx setup. Ctrl-C stops
both.

Other targets:

| Target                  | Description                                   |
| ----------------------- | --------------------------------------------- |
| `make dev`              | Run the API and frontend together             |
| `make run`              | Start Postgres, run migrations, start the API |
| `make frontend`         | Start the frontend dev server                 |
| `make migrate`          | Start Postgres and run migrations             |
| `make build`            | Build the binary to `bin/stockpot`            |
| `make test`             | Run Go and frontend unit tests                |
| `make test-go`          | Run Go unit tests                             |
| `make test-frontend`    | Run frontend unit tests                       |
| `make test-integration` | Start Postgres and run integration tests      |
| `make lint`             | Check Go and frontend linting and formatting  |
| `make fmt`              | Format Go and frontend code                   |
| `make hooks`            | Install the git pre-commit hook               |
| `make db`               | Start Postgres and wait until it's healthy    |
| `make db-stop`          | Stop Postgres                                 |

Use `CONFIG=path/to/config.yaml` to override the default config file
(`configs/stockpot.yaml`).

Run `make hooks` once after cloning to enable the pre-commit hook, which runs
`make lint` before each commit. Go linting uses golangci-lint, pinned in
`tools/go.mod` and run via `go tool`, so no separate install is needed.
