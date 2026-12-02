# Spectivis Cloud sample: Laravel Go

A small Laravel Go guestbook that shows the parts of an app Spectivis Cloud runs for you.

| Part | How the page shows it |
|---|---|
| Database | Entries are rows in the database, created by the release command `./app migrate --force`. The app reads `DATABASE_URL` and picks the MySQL/MariaDB (`mariadb://`, `mysql://`) or Postgres (`postgres://`) driver from its scheme. |
| Queue | Saving an entry dispatches a job. The entry reads "processed" once the queue worker (`./app queue:work`) has run it. |
| Scheduler | A task runs every minute and records the time. The page shows the last heartbeat. |
| Health check | `GET /up` is the framework's built-in health route. It answers without running any middleware or touching the database. |
| Trusted proxies | The app trusts `X-Forwarded-*` headers from `10.0.0.0/8`, `172.16.0.0/12` and `192.168.0.0/16`, the ranges the edge uses. |

There is no Redis. The page is an Inertia page with one small React component.

## Deploy it on Spectivis Cloud

1. In Spectivis Cloud, choose New app, then "Deploy a sample", then Laravel Go.
2. Leave the Laravel Go preset on. It builds the frontend with `npm ci && npm run build`, sets the release command to `./app migrate --force`, and turns on the queue worker (`./app queue:work`) and the scheduler (`./app schedule:run`).
3. Open the app. Add an entry, and within a minute the entry shows as processed and the heartbeat time appears.

While an environment is asleep, queue jobs and scheduled tasks pause. Entries wait and the heartbeat stops until the next visit wakes it.

## Run it locally

You need Go 1.27, Node 24, and a MySQL or Postgres database.

```
npm ci && npm run build
export APP_KEY="$(go run . key:generate --show)"
export SERVER_HOST=127.0.0.1
export SERVER_PORT=8080
export DATABASE_URL='mariadb://root:root@localhost:3306/guestbook'
# or: export DATABASE_URL='postgres://postgres:postgres@localhost:5432/guestbook'
go run . migrate --force
go run .                  # in a first terminal
go run . queue:work       # in a second terminal
go run . schedule:run     # in a third terminal, or run app:record-heartbeat directly
```

On Spectivis Cloud the app listens on `SERVER_HOST`/`SERVER_PORT`, which the platform sets from its own `PORT`. Locally the framework listens on `127.0.0.1:8000` unless `SERVER_HOST` and `SERVER_PORT` say otherwise.

## Test it

```
go test ./...
```

The tests use a throwaway database named by the framework, so they need a database server. Point `DATABASE_URL` at one first.

## Build check

`railpack plan .` with Railpack 0.43.0 detects the Golang provider and would build the binary as `out`. The Spectivis preset changes that plan: it adds Node, runs `npm ci && npm run build` before the Go build so the Vite assets exist, and builds the binary as `app` (`go build -o app .`). So the start command is `./app`, the release command is `./app migrate --force`, and the worker commands are `./app queue:work` and `./app schedule:run`.
