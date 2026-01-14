# Logs Management

Lightweight Docker log reader that tails Docker JSON log files, stores a small log index in SQLite, and ships a simple HTML UI.

This project is intentionally minimal: one container reads logs from other containers, keeps 3 core fields, and shows details on demand.
![Screenshot aplikasi](./Screenshot%202026-01-14%20at%2016.28.24.png)
## Features
- Reads `/var/lib/docker/containers/*/*-json.log` (read-only mount).
- Parses Docker JSON log format.
- Supports plain logs and JSON logs with fields like `time`, `level`, `message`.
- Stores `timestamp`, `level`, `message` plus optional `meta` for details.
- Simple UI with row click to show details.
- Optional login (UI_USER/UI_PASSWORD) stored in localStorage.
- Retention cleanup job.

## How it works
1) Your backend logs to stdout/stderr inside Docker.
2) Docker writes JSON logs to `/var/lib/docker/containers/<id>/<id>-json.log`.
3) logs-management tails the file(s), parses each line, and writes to SQLite.
4) UI reads from `/logs` and renders a simple table.

## Quick start
1) Copy env file:
   cp .env.example .env
2) Set the containers you want to monitor:
   LOG_CONTAINER_NAMES=my-backend,another-backend
3) Set UI credentials (optional):
   UI_USER=admin
   UI_PASSWORD=change-me
4) Build & run:
   docker compose build
   docker compose up
5) Open:
   http://localhost:8081

## Log formats supported
- Plain text: stored as INFO with current time.
  Example: `API server started`
- Bracket prefix:
  `[INFO] hello`
  `[WARN] slow query`
  `[ERROR] bad request`
- JSON log:
  `{"time":"2024-01-01T10:00:00Z","level":"error","message":"boom","stack":"..."}`  
  Extra fields go to `meta` and show in detail view.

## Configuration (.env)
Container targeting:
- `LOG_CONTAINER_NAMES`: comma-separated container names (required if IDs not set).
- `LOG_CONTAINER_IDS`: comma-separated container IDs (required if names not set).
- `CONTAINERS_DIR`: default `/containers`.

Storage:
- `DB_PATH`: default `/data/logs.db`.
- `SCHEMA_PATH`: default `/app/migrations/schema.sql`.
- `RETENTION_DAYS`: default `14`.

UI + API:
- `HTTP_ADDR`: default `:8080`.
- `LOGS_LIMIT`: default `500`.
- `UI_DIR`: default `/app/ui`.
- `UI_USER`: set to enable login.
- `UI_PASSWORD`: set to enable login.

Reader behavior:
- `START_AT_END`: default `true`.
- `POLL_INTERVAL`: default `500ms`.

## UI login behavior
- If `UI_USER`/`UI_PASSWORD` are set, `/logs` requires Basic auth.
- The UI shows a simple login panel on first load.
- Credentials are stored in localStorage for the browser session.

## Security notes
- Only read-only mount of `/var/lib/docker/containers`.
- No Docker socket access.
- Data stays local; no log shipping.
- If you expose the UI externally, set credentials.

## Credits
Made with AI, vibes coding enjoyer.
