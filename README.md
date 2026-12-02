# Spectivis Cloud sample: Laravel Go

A small Laravel Go guestbook that shows the parts of an app Spectivis Cloud runs for you.

| Part | How the page shows it |
|---|---|
| Database | Entries are rows in the database, created by the release command `./app migrate --force`. The app reads `DATABASE_URL` and picks the MySQL/MariaDB (`mariadb://`, `mysql://`) or Postgres (`postgres://`) driver from its scheme. |
| Queue | Saving an entry dispatches a job. The entry reads "processed" once the queue worker (`./app queue:work`) has run it. |
| Scheduler | A task runs every minute and records the time. The page shows the last heartbeat. |
| File uploads | An entry can have a photo of up to 2 MB, saved on the `public` disk in `storage/app/public`, which is the persistent folder, and served from `/storage`. |
| Health check | `GET /up` is the framework's built-in health route. It answers without touching the database. |
| Broadcasting | With Reverb on, the queue job broadcasts `entry.processed` and an open page marks the entry processed without a reload. |
| Trusted proxies | The app trusts `X-Forwarded-*` headers from `10.0.0.0/8`, `172.16.0.0/12` and `192.168.0.0/16`, the ranges the edge uses. |

There is no Redis. The page is an Inertia page with one React component and the same stylesheet and fonts as the other Spectivis Cloud samples. Browsers connect to Reverb with the Pusher client, since Reverb speaks the Pusher protocol.

## Deploy it on Spectivis Cloud

1. In Spectivis Cloud, choose New app, then "Deploy a sample", then Laravel Go.
2. Leave the Laravel Go preset on. It builds the frontend with `npm ci && npm run build`, builds the binary as `app`, sets the release command to `./app migrate --force`, and turns on the queue worker (`./app queue:work`) and the scheduler (`./app schedule:run`).
3. Open the app. Add an entry, and within a minute the entry shows as processed and the heartbeat time appears.

To see broadcasting, turn on Reverb in the environment's settings and redeploy. Cloud runs `./app reverb:start` as another process, sets `BROADCAST_CONNECTION=reverb`, the `REVERB_*` values that point the app at Reverb inside its own instance and the `VITE_REVERB_*` values browsers use, and sends `/app/*` to it. The page reads the `VITE_REVERB_*` values when it renders, so the build needs none of them. An open page keeps the environment awake.

While an environment is asleep, queue jobs and scheduled tasks pause. Entries wait and the heartbeat stops until the next visit wakes it. Turn off "Sleep when idle" to keep them running.

On Spectivis the commands are `./app ...`, not `./out ...`: the preset names the binary `app`.

## Run it locally

You need Go 1.27, Node 24, and a MySQL, MariaDB or Postgres database.

```
npm ci && npm run build
export APP_KEY="$(go run . key:generate --show)"
export SERVER_HOST=127.0.0.1
export SERVER_PORT=8080
export APP_URL=http://localhost:8080
export DATABASE_URL='mariadb://root:root@localhost:3306/guestbook'
# or: export DATABASE_URL='postgres://postgres:postgres@localhost:5432/guestbook'
go run . migrate --force
go run .                  # in a first terminal
go run . queue:work       # in a second terminal
go run . schedule:run     # in a third terminal; it runs the due tasks once, so repeat it each minute
```

For broadcasting locally, also set `BROADCAST_CONNECTION=reverb`, `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET`, `REVERB_HOST=127.0.0.1`, `REVERB_PORT=8081`, `REVERB_SCHEME=http`, `REVERB_SERVER_HOST=127.0.0.1`, `REVERB_SERVER_PORT=8081`, `VITE_REVERB_APP_KEY` (the same key), `VITE_REVERB_HOST=localhost`, `VITE_REVERB_PORT=8081` and `VITE_REVERB_SCHEME=http`, then run `go run . reverb:start` in a fourth terminal.

On Spectivis Cloud the app listens on `SERVER_HOST`/`SERVER_PORT`, which the platform sets. Locally the framework listens on `127.0.0.1:8000` unless they say otherwise.

## Test it

```
go test ./...
```

The tests use a throwaway database named by the framework, so they need a database server. Point `DATABASE_URL` at one first.

## Build check

`railpack plan .` with Railpack 0.43.0 detects the Golang provider, installs Go 1.27 and would build the binary as `out` with `go build -ldflags="-w -s" -o out`. The Spectivis preset changes that plan: it adds Node, runs `npm ci && npm run build` before the Go build so the Vite assets exist, and builds the binary as `app` (`go build -ldflags="-w -s" -o app .`). So the start command is `./app`, the release command is `./app migrate --force`, and the worker commands are `./app queue:work` and `./app schedule:run`.
