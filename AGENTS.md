# AGENTS.md

Guidance for AI coding agents working in this repository. This file is the single source of truth: `CLAUDE.md` only imports it.

## What this is

A small Telegram bot written in Go. It answers price commands using the Binance public API, gets US stock prices from Twelve Data, scrapes a USDEUR cash rate from europound.es, and sends price alerts stored in a local SQLite file. It is a single process with no web server and no queue.

## Commands

Run everything from the repository root. `.env` and `sqlite-database.db` are opened with relative paths, so starting the bot from another folder fails on `.env` and leaves an empty database behind.

```bash
cp .env.example .env          # first time only, then set TOKEN
go mod download               # fetch dependencies
go build -o cryptoBot .       # build
go vet ./...                  # static checks
gofmt -l .                    # must print nothing
go test ./...                 # works offline, does not touch the real database
go run .                      # start the bot (see the warning below)
```

- **CGO is required.** `go-sqlite3` is a C library. With `CGO_ENABLED=0` the build succeeds, but the bot exits at startup with "go-sqlite3 requires cgo". You need a C compiler.
- **The bot is meant to run in Docker.** `docker compose up -d --build` builds and starts it. The container mounts the repository folder at `/data`, its working directory, so it uses the local `.env` and `sqlite-database.db`. It runs the binary from the image, so code changes need `--build`. `.dockerignore` keeps the token and the database out of the image: add any new secret or data file there.
- **No Go installed?** Use a container: `docker run --rm -v "$PWD":/src -w /src golang:latest go vet ./...`
- `cryptoBot` is not in `.gitignore`. Do not commit the binary.

**Do not start the bot just to check a change.** It connects with the real token and sends real alerts to the chats saved in `sqlite-database.db`. Telegram also allows only one polling process per token, so a second copy conflicts with a running one. Check changes with `go build`, `go vet` and tests. Run the bot only when asked.

## Layout

| Path | Responsibility |
| --- | --- |
| `main.go` | Creates the database, builds the bot, registers handlers, then runs polling and the alert loop together |
| `handler/handler.go` | `LoadHandler` maps commands to functions and formats replies. `PullNotifications` is the alert loop |
| `commands/` | Logic behind each command. Does not send Telegram messages |
| `repo/` | SQLite access. `db.go` opens and closes connections, `repo.go` has the queries and the table definition |
| `utils/apiCall.go` | Binance 24h ticker client |
| `utils/stockApi.go` | Twelve Data client for stock quotes and the EUR/USD rate |
| `utils/parallel.go` | `Parallelize` runs functions in goroutines and waits for all of them |
| `model/price.go` | `Price`, the Binance ticker response. All prices are strings |
| `config/config.go` | Loads `.env`: `TOKEN`, and the optional `BINANCE_URL`, `ALERT_INTERVAL_SECONDS` and `TWELVE_DATA_API_KEY` |

Tests sit next to the code in `commands/`, `config/`, `repo/` and `utils/`. `handler/` and `main.go` have none.

Dependencies point one way: `handler` -> `commands` -> `repo` and `utils` -> `model`. Keep it that way.

## Telegram commands

| Command | Behaviour |
| --- | --- |
| `/price [symbol]` | Last price. Default `BTCEUR` |
| `/historic [symbol]` | Change against the price 24 hours ago, plus a GIF |
| `/summary [symbol]` | Both of the above as text |
| `/stock [symbol]` | US stock price in dollars, with euros in brackets. Default `NVDA` |
| `/exchange` | USDEUR rate from europound.es: what the Valencia office pays when it buys dollars |
| `/notification add <symbol> <condition> <value>` | Create a price alert. Condition is `>` or `<` |
| `/notification add-exchange <condition> <value>` | Create a USDEUR alert |
| `/notification add-stock <symbol> <condition> <value>` | Create a stock alert, value in dollars |
| `/notification remove-stock <symbol> <condition> <value>` | Remove a stock alert |
| `/notification remove <symbol> <condition> <value>` | Remove an alert. All three must match |
| `/notification list` | List the alerts for this chat |

`main.go` also replies to any plain text that contains "crypto".

### Adding a command

1. Put the logic in a new file in `commands/`. Return values and an `error`, and do not import the bot.
2. Register it in `LoadHandler` in `handler/handler.go`. `main.go` picks it up from the map.
3. Add it to the table above and to both command lists in `README.md`. The README is still missing `add-exchange`.

## How alerts work

`PullNotifications` sleeps for `ALERT_INTERVAL_SECONDS` (default 60), loads every row, and checks them one by one with one HTTP request per row. When an alert matches, it sends a message and lowers `notify_counter`, which starts at 3. At 0 the row is deleted.

The only table is `crypto_notifications`. `user_id` holds the chat ID, so alerts in a group belong to the group. `current_value` is never written and `updated_at` is never updated after insert.

There are no migrations. `Create_tables` uses `CREATE TABLE IF NOT EXISTS`, so a changed definition does not reach an existing database.

## Traps

- **The exchange rate depends on the europound.es page.** `findUsdBuyRate` in `commands/scraper.go` reads `offices[].r.USD.buy` from the `EP_DATA` object in `script#europound-app-js-extra`, for the office in `EXCHANGE_OFFICE`. The visible table shows a general rate (0.904 when Valencia was 0.905), so do not read that instead. The site's prices API needs a key.
- **The alert loop only logs errors.** If the page changes again or the stock key stops working, the chat commands reply with an error, but alerts just stop. Look for `Error checking` in the logs.
- **Stock alerts share the `symbol` column.** They are saved as `STOCK:NVDA`, because the table has no type column and no migrations.
- **Stock requests are limited.** The free plan allows 800 a day and 8 a minute. `StockMaxAge` checks less often when there are more stocks, and alerts only run in US market hours. `TestStockAlertsStayBelowTheDailyLimit` guards this: keep it passing. The plan covers US stocks only, so `NVD.DE` does not work.
- **Keep the stock key out of URLs.** It goes in the `Authorization` header, because Go prints the full URL in its errors.
- **Compare values are parsed as 32-bit floats.** `0.1` is stored as `0.10000000149011612`. Add and remove both use `strconv.ParseFloat(value, 32)`, and the delete query matches on the exact value. Changing one side only makes existing alerts impossible to remove.
- **Errors in `repo/` stop the whole bot.** They call `log.Fatal`, which the `recover()` in the `/notification` handler cannot catch.
- **Missing arguments panic on purpose.** `/notification` indexes the arguments without checking the length and relies on `recover()` to reply with the usage text.
- **An unknown symbol is not an error.** `GetApiCall` returns an empty `Symbol` and a nil error, so check `p.Symbol == ""`.
- **Settings belong in `.env`, not in the code.** Servers can need different values, so do not edit the source on a server. Add new settings to `config/config.go` with a default, and to `.env.example`.
- **Binance blocks US servers.** `api.binance.com` answers with error 451 there. Set `BINANCE_URL=https://api.binance.us`, which has no EUR pairs: the default `BTCEUR` is unknown there, but `BTCUSDT` works.

## Known bugs

Checked on 2026-12-24. Remove an entry when you fix it.

- **Symbols longer than 8 characters become `BTCEUR`.** `GetApiCall` replaces them without an error. An alert for `1000SATSUSDT` is saved under that name but compared with the Bitcoin price.
- **Alert input is not validated.** A condition other than `>` or `<` is saved and never fires. A value that is not a number is saved as `0`. Both still reply "Notification created".
- **HTTP calls have no timeout.** One hanging request blocks the alert loop for everyone. `GetApiCall` also never closes the response body.

## Conventions

- Format with `gofmt`. Import local packages by module name, for example `cryptoTelegramBot/repo`.
- Use `?` placeholders for SQL values. `GetUserNotifications` builds its query with `fmt.Sprintf`: do not copy that.
- `repo/` uses names like `Open_db_Connect`. Match them when editing there, and use normal Go names in new files.
- Tests must not use the network or the real database. In `commands/`, call `useFakeWeb` to answer HTTP requests with sample data (any other host fails the test) and `useTempDB` to work in a temporary folder. `repo/` has its own `useTempDB`. Both change global state, so do not use `t.Parallel()`.

## Secrets and local data

`.env` holds the live bot token and `sqlite-database.db` holds real chat IDs. Both are ignored by git. Never print, copy or commit their contents. Use `.env.example` to see which keys exist.
