# Go API (professional-api-v2)

High-performance Go REST service mirroring the Python API, with **go-chi**, **DI**, and **testable** design.

## Endpoints

- **GET /v2/ping** – Health check (returns `success`).
- **GET /v2/fundingRate** – Funding rate (single or multi-exchange).
- **Orderflow indicators** (under `/v2`): **buyVolume** and **sellVolume** implemented (shared CVDService + `global_cvd`). **volumeDelta**, **volumeRatio**, **exchangePremium**, **anchoredCVD**, **klines** stubbed (501).

### Query params (funding rate & buy volume)

| Param            | Required | Description                                      |
|-----------------|----------|--------------------------------------------------|
| coin            | yes      | Coin (e.g. btc, eth).                            |
| exchange        | yes      | One or more exchanges, comma-separated.          |
| limit           | no       | 5, 10, 20, 50, 100, 500, 1000 (default 50).     |
| aggregationType | no       | `sum` (default) or `average` for multi-exchange.  |
| timestamp       | no       | Unix timestamp for end time (default: now).      |

## Design

- **DI:** Stores (Mongo, Redis) are created in `server.New`; each route file builds its own services and handlers from `Deps`.
- **Layers:** `handler` → `validator` → `service` → `store` (mongo/redis) and `data` (merge/aggregate).
- **Same logic as Python:** Redis key `INDICATOR:EXCHANGE:SYMBOL:TIMEFRAME`, Mongo pipeline with `$facet`, merge/aggregate per indicator.
- **Scalable wiring:** `Deps` holds only Mongo + Redis. Each route file creates its own services and handlers so the server never grows with 200+ endpoints.
- **One service per collection:** Endpoints that share a collection (e.g. buyVolume, sellVolume → `global_cvd`) share one service (e.g. `CVDService`).

## Run

```bash
export MONGO_URI="mongodb://..."
export REDIS_HOST=localhost
export REDIS_PORT=6379
export PORT=5000

go run ./cmd/server
```

## Test

```bash
go test ./...
```

## Layout

```
go-api/
├── cmd/server/              # main entry
├── internal/
│   ├── api/
│   │   ├── handler/         # funding_rate, buy_volume, sell_volume
│   │   └── routes/          # route files; Deps = {Mongo, Redis} only
│   │       ├── deps.go      # stores only
│   │       ├── routes.go   # Mount() – ping + v2 group
│   │       ├── funding_rate.go  # creates FundingRateService + handler
│   │       └── orderflow.go      # creates CVDService + buy/sell handlers
│   ├── store/
│   │   └── redis/           # indicator-wise cache files
│   │       ├── keys.go      # GetRedisKey, ToFloat64
│   │       ├── funding_rate.go
│   │       └── cvd.go
│   ├── config/
│   ├── data/                # merge, aggregate (funding + CVD)
│   ├── server/              # chi + middleware + routes.Mount
│   ├── service/
│   ├── store/
│   └── validator/
└── pkg/
```
