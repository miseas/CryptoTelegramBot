FROM golang:1.27-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# go-sqlite3 is a C library, so CGO must stay on
RUN CGO_ENABLED=1 go build -o /cryptoBot .

FROM debian:trixie-slim
# ca-certificates is needed for the HTTPS calls to Telegram, Binance and europound.es
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /cryptoBot /usr/local/bin/cryptoBot
# The bot reads .env and sqlite-database.db from its working directory
WORKDIR /data
CMD ["cryptoBot"]
