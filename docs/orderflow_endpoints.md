# Orderflow Endpoints

Documentation of orderflow indicator endpoints under `/v2`: request parameters, defaults, and how **exchange/symbol** and **date** are resolved and modified.

---

## Endpoint list

All are **GET** and mounted under the same router (e.g. `/v2/...`).

| Path | Request type | Catalog type | Notes |
|------|--------------|--------------|--------|
| `/buyVolume` | OrderflowVolumeRequest | CatalogTypeBuyVolume | Bucket-based |
| `/sellVolume` | OrderflowVolumeRequest | CatalogTypeSellVolume | Bucket-based |
| `/volumeDelta` | VolumeDeltaRequest | CatalogTypeVolumeDelta | Bucket + advanceFilter; **startTime modified** |
| `/volumeRatio` | OrderflowVolumeRequest | CatalogTypeOrderflow | Bucket-based |
| `/anchoredCVD` | AnchoredCVDRequest | CatalogTypeCVD | Bucket + anchor; **startTime modified** |
| `/klines` | (klines) | — | Single exchange, different validator |
| `/exchangePremium` | (exchange premium) | — | Different validator |
| `/botTracker` | OrderflowNoBucketRequest | CatalogTypeOrderflow | No bucket (fixed `all`) |
| `/slippage` | SlippageRequest | CatalogTypeOrderflow | No bucket + **tradeType** |
| `/transferOfContracts` | OrderflowNoBucketRequest | CatalogTypeOrderflow | No bucket |
| `/participationRatio` | OrderflowNoBucketRequest | CatalogTypeParticipationRatio | No bucket |
| `/marketOrderCount` | OrderflowVolumeRequest | CatalogTypeMarketOrderCount | Bucket-based |
| `/marketOrderAverageSize` | OrderflowVolumeRequest | CatalogTypeMarketOrderAverageSize | Bucket-based |
| `/limitOrderCount` | OrderflowVolumeRequest | CatalogTypeLimitOrderCount | Bucket-based |
| `/limitOrderAverageSize` | OrderflowVolumeRequest | CatalogTypeLimitOrderAverageSize | Bucket-based |
| `/buySellTradeCountRatio` | OrderflowVolumeRequest | CatalogTypeBuySellTradeCountRatio | Bucket-based |
| `/limitOrderCountRatio` | OrderflowVolumeRequest | CatalogTypeLimitOrderCountRatio | Bucket-based |
| `/marketOrderCountRatio` | OrderflowVolumeRequest | CatalogTypeMarketOrderCountRatio | Bucket-based |
| `/pdLevels` | PreviousLevelRequest | — | **Interval forced to 1d** |
| `/pwLevels` | PreviousLevelRequest | — | **Interval forced to 1d** |
| `/pmLevels` | PreviousLevelRequest | — | **Interval forced to 1d** |

---

## Parameters by request type

### 1. OrderflowVolumeRequest (buyVolume, sellVolume, volumeRatio, limit/market order endpoints)

| Param | Form key | Validation | Default | Description |
|-------|----------|------------|---------|-------------|
| coin | `coin` | required, min=1 | — | Base asset (e.g. btc, eth). **Lowercased** on bind. |
| exchange | `exchange` | — | (empty) | Comma-separated; optional. See [Exchange & symbol](#exchange--symbol). |
| timeframe | `timeframe` | oneof=1m 5m 15m 1h 4h 1d | **1m** | Candle/interval. |
| limit | `limit` | oneof=5 10 20 50 100 500 1000 | **50** | Number of points. |
| startTime | `startTime` | optional, number | (none) | Unix timestamp (seconds). |
| endTime | `endTime` | optional, number | (none) | Unix timestamp (seconds). |
| sort | `sort` | oneof=asc desc | **asc** | Time order. |
| marketTypes | `marketTypes` | oneof=all spot perpetuals perp_stable perp_coin | **all** | Filters which exchanges are allowed. |
| advanceFilter | `advanceFilter` | oneof=none normalize | **none** | Used only where applicable (e.g. volumeDelta overrides). |
| bucket | `bucket` | (in Transform) | **all** | See [Bucket](#bucket). |

### 2. VolumeDeltaRequest (volumeDelta)

Same as OrderflowVolumeRequest except:

- **advanceFilter**: oneof=`none` `anchor_1h` `anchor_4h` `anchor_1d`, default **none**.
- **Date manipulation**: If `advanceFilter` is not `none`, `params.StartTime` is **aligned backward** to the anchor boundary:
  - `StartTime = StartTime - (StartTime % anchorSeconds)`  
  (e.g. anchor_1h → 3600, anchor_4h → 14400, anchor_1d → 86400).

### 3. AnchoredCVDRequest (anchoredCVD)

| Param | Form key | Default | Notes |
|-------|----------|---------|--------|
| coin | `coin` | — | required |
| exchange | `exchange` | (empty) | Same resolution as volume request. |
| timeframe | `timeframe` | **1m** | |
| limit | `limit` | **50** | |
| startTime / endTime | `startTime`, `endTime` | (none) | Same time semantics; then **startTime is modified**. |
| sort | `sort` | **asc** | |
| marketTypes | `marketTypes` | **all** | |
| bucket | `bucket` | (empty → all) | |
| anchor | `anchor` | **1d** | oneof=1h 4h 1d |

**Date manipulation**: After resolving the time range, `params.StartTime` is aligned to the anchor period:

- `StartTime = StartTime - (StartTime % anchorSeconds)`  
- `anchorSeconds`: 1h → 3600, 4h → 14400, 1d → 86400 (default 86400 if unknown).

### 4. OrderflowNoBucketRequest (botTracker, transferOfContracts, participationRatio)

Same query shape as OrderflowVolumeRequest but **no `bucket`**. In Transform, bucket is fixed to **"all"**.

### 5. SlippageRequest (slippage)

Extends OrderflowNoBucketRequest with:

- **tradeType**: `tradeType`, oneof=`all` `buy` `sell`, default **all**. Passed through to service as `params.TradeType`.

### 6. PreviousLevelRequest (pdLevels, pwLevels, pmLevels)

| Param | Default | Notes |
|-------|---------|--------|
| coin, exchange, timeframe, limit, startTime, endTime, sort | (same as above) | |
| advanceFilter | **none** | oneof=none normalize |

**Date manipulation**: Previous levels are stored in **1d** bins. Regardless of request `timeframe`:

- **Interval is forced to 86400** (1d).
- Time range is parsed and resolved using this 1d interval (so start/end are day-aligned).
- `params.StartTime` and `params.EndTime` are the resolved 1d-aligned range.

---

## Defaults (Bind phase)

Applied when the query param is missing or empty:

| Parameter | Default |
|-----------|--------|
| timeframe | `1m` |
| sort | `asc` |
| marketTypes | `all` |
| advanceFilter | `none` (or endpoint-specific, e.g. volumeDelta / anchoredCVD) |
| limit | `50` |
| bucket | (empty string; Transform then treats as `all`) |
| anchor (anchoredCVD) | `1d` |
| tradeType (slippage) | `all` |

- **coin**: trimmed and **lowercased**.
- **exchange**: trimmed only (no default list at bind; list resolved in Transform).
- **startTime / endTime**: no default at bind; see [Date resolution](#date-resolution).

---

## Exchange & symbol

### Exchange (request → canonical)

- **Input**: `exchange` query param, comma-separated (e.g. `binance,bybit` or `binance_perp_stable`).
- **Parsing**: `parseExchangesWithRequested(exchange)`:
  - Splits on `,`, trims each part.
  - Each part is **normalized** via `normalizeExchange()`:
    - Trim + lowercase.
    - If the value exists in **ReverseExchangeMapping** (display → canonical), it is replaced by the canonical name (e.g. `binance_perp_stable` → `binance`).
    - Special case: `okx_qtrly` → `okxqtrly`.
  - Deduplicated by canonical name; order preserved.
- **When exchange is empty**: Transform builds the list from the **catalog** for the given **catalogType** and **coin**, filtered by **marketTypes** (all, spot, perpetuals, perp_stable, or perp_coin). Only exchanges that support the coin and are allowed for that market type are returned.
- **When exchange is non-empty**: Each requested value is normalized to canonical, checked against the catalog (exchange exists, coin supported) and **marketTypes**. Invalid exchange or unsupported coin@exchange returns 422.

So **exchanges in service params are always canonical** (e.g. `binance`, `bybit`). Response metadata can map back to display names via **ExchangeMapping** if needed.

### Symbol (exchange + coin → trading symbol)

- Services do **not** use `coin` or `exchange` directly for Redis/Mongo keys; they use **symbol**.
- **Symbol** is obtained with `constants.GetSymbol(exchange, coin)`:
  - **coin** is lowercased.
  - **exchange** is the canonical name (already normalized by the validator).
  - Lookup in **CoinSymbolMap[exchange][coin]** (e.g. binance + btc → btcusdt). If not found, a fallback by exchange type is used (e.g. binance → coin+usdt), otherwise returns **coin** unchanged.
- So: request `coin=btc` + resolved exchange `binance` → symbol `btcusdt`; exchange `bitmex` → `xbtusd`, etc.

---

## Date resolution and manipulation

### Interval

- **Interval** (seconds) comes from **timeframe**: `constants.Intervals[timeframe]` → 1m=60, 5m=300, 15m=900, 1h=3600, 4h=14400, 1d=86400. If missing, 60 is used.
- **Previous levels** ignore request timeframe and use **interval = 86400** (1d).

### parseTimeRange(startStr, endStr, interval, currentTs)

- **currentTs** = `roundDownTimestamp(now(), interval)` (current time aligned to interval).
- **startTime** (if provided): parsed as decimal unix seconds, then **rounded down** to interval: `roundDownTimestamp(ts, interval)`. Must not be in the future (≤ currentTs).
- **endTime** (if provided): parsed and rounded down to interval.
- If both start and end are given, end must be ≥ start.
- Returns pointers to start/end or nil if not provided.

### resolveTimeRange(startPtr, endPtr, limit, interval, currentTs)

Produces final **startTime** and **endTime** (both aligned to interval):

| startPtr | endPtr | Result |
|----------|--------|--------|
| nil | nil | endTime = currentTs; startTime = endTime - (limit−1)*interval - interval (so length is limit+1 then trimmed by service if needed) |
| set | nil | startTime = roundDown(*start); endTime = startTime + (limit−1)*interval |
| nil | set | endTime = roundDown(*end); startTime = endTime - (limit−1)*interval |
| set | set | startTime = roundDown(*start); endTime = min(roundDown(*end), startTime + (limit−1)*interval) |

So **all returned timestamps are aligned to the interval boundary** (floor).

### roundDownTimestamp(ts, interval)

- `ts - (ts % interval)` (integer division in Go: floor to multiple of interval).

### Special startTime modifications

1. **VolumeDelta** (when advanceFilter ∈ {anchor_1h, anchor_4h, anchor_1d}):  
   After normal time range resolution,  
   `params.StartTime = params.StartTime - (params.StartTime % anchorSeconds)`.

2. **AnchoredCVD**:  
   After normal time range resolution,  
   `params.StartTime = params.StartTime - (params.StartTime % anchorSeconds)`  
   with anchor 1h/4h/1d.

3. **Previous levels**:  
   Time range is resolved with **interval = 86400** and no extra startTime change beyond that alignment.

---

## Bucket

- **Query**: `bucket` (e.g. absent, `all`, `1`, `1,2,3`).
- **Parse**: `parseBucket(bucketStr)`:
  - Empty or blank → **["all"]**.
  - Comma-separated list; each part trimmed and lowercased. Allowed keys: **1, 2, 3, 4, 5, 6, 7, all**.
  - If `all` appears, result is **["all"]**.
  - Otherwise each key is mapped to a **label** via **BucketLabels**:  
    `1`→0To100, `2`→100To1k, `3`→1kTo10k, `4`→10kTo100k, `5`→100kTo1M, `6`→1MTo10M, `7`→10MPlus.  
  - Invalid key returns 422.
- **Result**: `params.Buckets` is a slice of these labels (or `["all"]`). Used by CVD/orderflow services to filter or aggregate by size bucket.

---

## Handler flow summary

1. **Bind**: Read query into request struct; apply defaults (timeframe, sort, limit, etc.); trim/lower where specified.
2. **Validate**: Struct tags (required, oneof, number, min). Returns 422 + message on failure.
3. **Transform**:  
   - Resolve **exchanges** (catalog + marketTypes + optional exchange filter).  
   - Resolve **bucket** (parseBucket).  
   - Compute **interval** from timeframe (or force 1d for previous levels).  
   - **parseTimeRange** then **resolveTimeRange** → StartTime, EndTime.  
   - Optionally **modify StartTime** (volumeDelta advanceFilter, anchoredCVD anchor).  
   - For slippage, set **TradeType** from request.  
4. **Service**: Uses `params.Exchanges`, `params.Coin`, and for each exchange calls `GetSymbol(exchange, params.Coin)` to get the symbol used for Redis/Mongo.

This document reflects the behavior in `internal/validator/orderflow_requests.go`, `internal/validator/util.go`, `internal/validator/indicator.go`, `internal/validator/volume.go`, and `pkg/constants/constants.go`.
