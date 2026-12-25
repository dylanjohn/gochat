# gochat

gochat is a small live chat for one group, built for phones. Everyone logs in with the same password and shares one room.

It uses Go's `net/http`, WebSockets through [`coder/websocket`](https://github.com/coder/websocket), and Postgres through [`pgx`](https://github.com/jackc/pgx).

## Run it locally

You need Go (the version in `go.mod` or newer) and a Postgres database. A free [Neon](https://neon.com) database works.

1. Create a `.env` file in the project folder. Keep the single quotes, because database URLs can contain `&`.

   ```sh
   CHAT_PASSWORD='choose-a-password'
   DATABASE_URL='postgresql://...'
   ```

2. Load the file and start the server.

   ```sh
   (set -a; source .env; set +a; go run .)
   ```

3. Open <http://localhost:8080> and log in.

The server creates the `messages` table the first time it starts. Git ignores `.env`, so your secrets stay out of the repo.

## Environment variables

| Name | Required | Purpose |
| --- | --- | --- |
| `CHAT_PASSWORD` | Yes | The password everyone logs in with. Changing it logs everyone out. |
| `DATABASE_URL` | Yes | The Postgres connection string. |
| `PORT` | No | The port to listen on. Defaults to `8080`. |

The server exits with an error if a required variable is missing.

## Deploy to Render

1. Create a **Web Service** from this repo.
2. Set the build command to `go build -o app .`
3. Set the start command to `./app`
4. Add `CHAT_PASSWORD` and `DATABASE_URL` as environment variables, without quotes around the values.

Render sets `PORT` for you.

## Run the tests

```sh
go test -race ./...
```

The tests cover login, logout, and page protection. They don't need a database.

## Code layout

| File | Contents |
| --- | --- |
| `main.go` | Environment variables, setup, and routes |
| `handlers.go` | Home page and WebSocket handlers |
| `room.go` | `Room` and `Client`, which pass messages between browsers |
| `store.go` | Database code |
| `auth.go` | Login, logout, and the check that protects pages |
| `index.html` | The chat page |

## Limits

- Messages can be up to 2000 bytes.
- New visitors see the last 50 messages.
- Messages don't show who sent them.
- The page doesn't reconnect by itself. Refresh it if it says "disconnected".
