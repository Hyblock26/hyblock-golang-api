# Phase 1 — Request Parameters Analysis

## Summary of request structs scanned

| Request struct | File | Key fields (beyond common) |
|----------------|------|----------------------------|
| OrderbookRequest | orderbook_requests.go | Depth, CatalogType, Params |
| OrderflowVolumeRequest | orderflow_requests.go | Bucket, AdvanceFilter |
| VolumeDeltaRequest | orderflow_requests.go | embeds OrderflowVolumeRequest; AdvanceFilter oneof anchor_* |
| AnchoredCVDRequest | orderflow_requests.go | Bucket, Anchor (1h/4h/1d) |
| OrderflowNoBucketRequest | orderflow_requests.go | (no Bucket) |
| SlippageRequest | orderflow_requests.go | embeds OrderflowNoBucketRequest; TradeType |
| PreviousLevelRequest | orderflow_requests.go | (same as klines-style) |
| OpenInterestRequest | open_interest_requests.go | embeds openInterestBase; AdvanceFilter |
| OpenInterestDeltaRequest | open_interest_requests.go | AdvanceFilter anchor_* |
| AnchoredOIDeltaRequest | open_interest_requests.go | Anchor |
| openInterestBase | open_interest_requests.go | Coin, Exchange, Timeframe, Limit, StartTime, EndTime, Sort, MarketTypes (no AdvanceFilter) |
| FundingRateRequest | funding_rate_requests.go | AggregationType |
| KlinesRequest | klines_requests.go | (single exchange; no MarketTypes) |
| ExchangePremiumRequest | exchange_premium_requests.go | Exchange1, Exchange2, Mode (no single Exchange) |
| TopTraderRequest | top_trader_requests.go | AdvanceFilter oneof none anchor_* (no MarketTypes) |
| TrueRetailRequest | true_retail_requests.go | (single exchange; advanceFilter none\|normalize) |
| WhaleRetailRequest | whale_retail_requests.go | AdvanceFilter anchor_* |
| NetLongShortRequest | net_long_short_requests.go | AdvanceFilter anchor_*, MarketTypes |
| GlobalAccountRequest | global_account_requests.go | AdvanceFilter anchor_* |
| AnchoredGlobalAccountRequest | global_account_requests.go | Anchor (no AdvanceFilter) |
| AnchoredWhaleRetailRequest | whale_retail_requests.go | Anchor |
| AnchoredNetLongShortRequest | net_long_short_requests.go | Anchor, MarketTypes |
| TopTraderNoneNormalizeRequest | top_trader_requests.go | (advanceFilter none\|normalize) |

---

## Candidate domain parameter groups

### 1. **Coin + Exchange + MarketTypes** (symbol/venue selection)

- **Fields**: `Coin` (required), `Exchange` (optional comma-separated), `MarketTypes` (endpoint-wise: see below).
- **Validation**: `coin` required,min=1; `exchange` no tag; `marketTypes` omitempty, oneof per endpoint: **all, spot, perpetuals** (orderbook, orderflow volume/CVD/bot/slippage/limit orders) or **all, perp_stable, perp_coin** (funding rate, open interest, net long short, transferOfContracts, participationRatio).
- **Defaults**: MarketTypes → "all" when empty. Coin/Exchange trimmed and lowercased on bind.
- **Transformation**: `parseExchangesWithRequested(exchange)`, catalog resolution via `catalog.GetCatalog(catalogType)` + `MarketTypeExchanges[marketTypes]`, coin support check per exchange; invalid exchange or coin@exchange → 422.
- **Used by**: OrderbookRequest, OrderflowVolumeRequest, OrderflowNoBucketRequest, AnchoredCVDRequest, FundingRateRequest, OpenInterestRequest (via openInterestBase), NetLongShortRequest, (KlinesRequest/TrueRetail/TopTrader/WhaleRetail/GlobalAccount use single-exchange variant or no MarketTypes).

### 2. **Time range (date range)**

- **Fields**: `StartTime`, `EndTime` (string unix timestamps).
- **Validation**: omitempty, number.
- **Defaults**: None at bind; resolution in transform.
- **Transformation**: `parseTimeRange(startStr, endStr, interval, currentTs)` → round down to interval, start not future, end ≥ start; then `resolveTimeRange(startPtr, endPtr, limit, interval, currentTs)` → final StartTime/EndTime (int64) aligned to interval. Uses `roundDownTimestamp`, `nowUnix()`.
- **Used by**: All indicator/orderbook/orderflow/klines/open interest/top trader/whale/net long short/global account/previous level requests that have StartTime/EndTime.

### 3. **Timeframe + interval**

- **Fields**: `Timeframe` (1m | 5m | 15m | 1h | 4h | 1d).
- **Validation**: omitempty, oneof=1m 5m 15m 1h 4h 1d.
- **Defaults**: Timeframe → "1m" when empty.
- **Transformation**: `interval = constants.Intervals[timeframe]` (default 60); used in time range resolution and service params.
- **Used by**: All requests that have a timeframe field (orderbook, orderflow, funding, klines, open interest, top trader, true retail, whale, net long short, global account, exchange premium, previous level).

### 4. **Pagination (limit)**

- **Fields**: `Limit` (int).
- **Validation**: omitempty, oneof=5 10 20 50 100 500 1000.
- **Defaults**: Limit → 50 (constants.DefaultLimit) when 0/empty.
- **Transformation**: Passed through to service params; used in `resolveTimeRange(..., limit, ...)`.
- **Used by**: Every request struct that has Limit (all of them).

### 5. **Sort / order**

- **Fields**: `Sort` (asc | desc).
- **Validation**: omitempty, oneof=asc desc.
- **Defaults**: Sort → "asc" (constants.SortAsc).
- **Transformation**: Passed through to service params.
- **Used by**: All indicator/orderbook/orderflow/klines/open interest/top trader/whale/net long short/global account/exchange premium/previous level requests.

### 6. **AdvanceFilter**

- **Fields**: `AdvanceFilter` (string).
- **Validation**: Varies by endpoint — none|normalize (orderbook, klines, open interest, true retail, previous level); none|anchor_1h|anchor_4h|anchor_1d (volume delta, top trader, whale, net long short, global account).
- **Defaults**: AdvanceFilter → "none" (or AdvanceFilterNone) when empty.
- **Transformation**: Passed through; some endpoints align StartTime to anchor boundary when advanceFilter is anchor_*.
- **Used by**: OrderbookRequest, OrderflowVolumeRequest, OrderflowNoBucketRequest, VolumeDeltaRequest, OpenInterestRequest, KlinesRequest, ExchangePremiumRequest, TopTraderRequest, TrueRetailRequest, WhaleRetailRequest, NetLongShortRequest, GlobalAccountRequest, PreviousLevelRequest.

### 7. **Bucket** (orderflow/CVD only)

- **Fields**: `Bucket` (string, e.g. "all", "1", "1,2,3").
- **Validation**: Checked in transform (parseBucket): allowed 1–7, all.
- **Defaults**: Empty → ["all"].
- **Transformation**: `parseBucket(bucketStr)` → slice of labels (0To100, 100To1k, …).
- **Used by**: OrderflowVolumeRequest, VolumeDeltaRequest, AnchoredCVDRequest.

### 8. **Anchor** (anchored endpoints)

- **Fields**: `Anchor` (1h | 4h | 1d).
- **Validation**: omitempty, oneof=1h 4h 1d.
- **Defaults**: Often "1d" for anchored CVD/global account.
- **Transformation**: StartTime aligned: `StartTime - (StartTime % anchorSeconds)`.
- **Used by**: AnchoredCVDRequest, AnchoredOIDeltaRequest, AnchoredGlobalAccountRequest, AnchoredWhaleRetailRequest, AnchoredNetLongShortRequest.

---

## Repetition patterns

### Struct fields

- **Coin, Exchange, Timeframe, Limit, StartTime, EndTime, Sort** appear in almost every request; **MarketTypes** in many; **AdvanceFilter** in most.
- **Bind**: Same parsing pattern everywhere — `strings.TrimSpace(strings.ToLower(q.Get("coin")))`, etc.; limit parsed with `strconv.Atoi`.
- **Defaults**: Timeframe="1m", Sort="asc", MarketTypes="all", AdvanceFilter="none", Limit=50 repeated in Bind* functions across 15+ files.

### Validation

- Same go-validator pattern: `defaultValidate.Struct(req)`; on error return 422 and `fieldErrorToMessage(errs[0])`.
- Struct tags for Coin, Timeframe, Limit, StartTime, EndTime, Sort, MarketTypes, AdvanceFilter are identical across endpoints where the field exists.

### Transformation

- **Catalog + exchange resolution**: Same pattern in `toOrderflowParamsFromVolumeRequest`, `validateIndicatorBase`, `toFundingRateParams`, `TransformOrderbookRequest`, `toKlinesParams` — get catalog by type, filter by marketTypes, parse exchanges, validate coin@exchange.
- **Time range**: `parseTimeRange` + `resolveTimeRange` + `roundDownTimestamp` used in orderflow, orderbook, funding, klines, open interest, top trader, whale, net long short, global account, previous level.

---

## Endpoints per group (concise)

| Group | Endpoints / request types |
|-------|---------------------------|
| Coin+Exchange+MarketTypes | Orderbook, Orderflow*, FundingRate, OpenInterest*, NetLongShort*, (Klines/TrueRetail/TopTrader/WhaleRetail/GlobalAccount use coin+exchange, single-exchange or no marketTypes) |
| Time range | All that have StartTime/EndTime (above + Klines, ExchangePremium, PreviousLevel, etc.) |
| Timeframe | All listed above |
| Limit | All |
| Sort | All |
| AdvanceFilter | Orderbook, Orderflow, OpenInterest, Klines, ExchangePremium, TopTrader, TrueRetail, WhaleRetail, NetLongShort, GlobalAccount, PreviousLevel |
| Bucket | OrderflowVolume, VolumeDelta, AnchoredCVD |
| Anchor | AnchoredCVD, AnchoredOIDelta, AnchoredGlobalAccount, AnchoredWhaleRetail, AnchoredNetLongShort |

---

## Logic belonging to each group

- **Validation**: Struct tags (required, oneof, number, min) on the shared fields; endpoint-specific validators (e.g. advanceFilter oneof) stay on the request or a small extension.
- **Defaults**: Timeframe, Sort, MarketTypes, AdvanceFilter, Limit (and where applicable Depth, Bucket, Anchor) set when empty/zero in Bind or SetDefaults.
- **Transformation**: Exchange/catalog resolution and time range resolution are shared (validateIndicatorBase, parseTimeRange, resolveTimeRange); bucket parsing is shared (parseBucket); anchor alignment is a small shared pattern (StartTime % anchorSeconds). Endpoint-specific transform (e.g. OrderbookParams depth, KlinesParams single exchange) remains in the request or service param builder.

---

# Phase 2 — Proposed shared domain param structs

## 1. IndicatorBaseParams (coin, exchange, timeframe, limit, time range, sort)

Reusable block used by klines, orderbook, orderflow, funding, open interest, top trader, true retail, whale, net long short, global account, previous level.

**Fields**: Coin, Exchange, Timeframe, Limit, StartTime, EndTime, Sort (same types and form/validate tags as today).

**Location**: `internal/validator/params_base.go` (same package to use existing parseTimeRange, constants, etc.).

**Logic**:
- **Bind**: Parse from `url.Values` (trim, lower, atoi for limit) — shared helper `bindIndicatorBase(q, b *IndicatorBaseParams)`.
- **Defaults**: Timeframe="1m", Sort="asc", Limit=50 in the same helper (no separate SetDefaults on the struct for this phase; keep behavior identical to current Bind functions).
- **Validation**: Struct tags on the fields; validation remains in each request’s Validate (e.g. `defaultValidate.Struct(req)` validates promoted fields).
- **Transformation**: Not moved into the struct; each endpoint keeps its own Transform that uses catalog and builds the specific service param type (KlinesParams, OrderbookParams, IndicatorQueryParams, etc.).

## 2. Optional future extractions (not implemented in Phase 3)

- **MarketTypesParams**: MarketTypes with default "all" — for orderbook, orderflow, funding, net long short.
- **AdvanceFilterParams**: AdvanceFilter with default "none" — oneof varies by endpoint (none|normalize vs none|anchor_*), so may remain per-request.
- **DateRangeParams**: Could be StartTime/EndTime only; currently always used with Timeframe/Limit for resolution, so left inside IndicatorBaseParams for simplicity.
- **PaginationParams**: Limit only; currently bundled with IndicatorBaseParams.
- **SortingParams**: Sort only; currently bundled with IndicatorBaseParams.

No new package or new dependencies: shared struct and helper live in `internal/validator`.

---

# Phase 3 — One example refactor (KlinesRequest)

## What was done

- **New file** `internal/validator/params_base.go`: defines `IndicatorBaseParams` (Coin, Exchange, Timeframe, Limit, StartTime, EndTime, Sort) and `bindIndicatorBase(q, b *IndicatorBaseParams)` to parse and apply common defaults.
- **Refactored** `internal/validator/klines_requests.go`: `KlinesRequest` embeds `IndicatorBaseParams` and adds only `AdvanceFilter`; `BindKlinesRequest` calls `bindIndicatorBase` then sets AdvanceFilter default. No change to `ValidateKlinesRequest` or `TransformKlinesRequest` (they still use promoted fields).

## Diffs

### New file: internal/validator/params_base.go

```go
// IndicatorBaseParams: Coin, Exchange, Timeframe, Limit, StartTime, EndTime, Sort (same tags as before).
// bindIndicatorBase(q, b *IndicatorBaseParams): fills from url.Values and sets Timeframe=1m, Sort=asc, Limit=50.
```

### internal/validator/klines_requests.go

**Before (struct + bind):**
```go
type KlinesRequest struct {
	Coin          string `form:"coin" validate:"required,min=1"`
	Exchange      string `form:"exchange"`
	Timeframe     string `form:"timeframe" validate:"omitempty,oneof=1m 5m 15m 1h 4h 1d"`
	Limit         int    `form:"limit" validate:"omitempty,oneof=5 10 20 50 100 500 1000"`
	StartTime     string `form:"startTime" validate:"omitempty,number"`
	EndTime       string `form:"endTime" validate:"omitempty,number"`
	Sort          string `form:"sort" validate:"omitempty,oneof=asc desc"`
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

func BindKlinesRequest(q url.Values) *KlinesRequest {
	req := &KlinesRequest{ ... 15 lines of assign + defaults ... }
	return req
}
```

**After (embed + shared bind):**
```go
type KlinesRequest struct {
	IndicatorBaseParams
	AdvanceFilter string `form:"advanceFilter" validate:"omitempty,oneof=none normalize"`
}

func BindKlinesRequest(q url.Values) *KlinesRequest {
	req := &KlinesRequest{}
	bindIndicatorBase(q, &req.IndicatorBaseParams)
	req.AdvanceFilter = strings.TrimSpace(strings.ToLower(q.Get("advanceFilter")))
	if req.AdvanceFilter == "" {
		req.AdvanceFilter = constants.AdvanceFilterNone
	}
	return req
}
```

- Removed unused import `strconv` from klines_requests.go.
- Validate and Transform unchanged; behavior and API contract preserved.
