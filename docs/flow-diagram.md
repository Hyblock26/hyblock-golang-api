# Go API – Flow Diagram

## 1. Startup & wiring

```mermaid
flowchart LR
    subgraph Entry
        main["main()"]
        config["config.Load()"]
        server["server.New(ctx, cfg)"]
    end
    main --> config
    config --> server

    subgraph ServerInit["Server initialization"]
        Mongo["Mongo Client"]
        Redis["Redis Client"]
        Catalog["Catalog Loader\n(DB → exchange/coin cache)"]
        Deps["Deps\n(Mongo, Redis, Catalog)"]
        Chi["Chi Router\n+ middleware"]
        Mount["routes.Mount(r, deps)"]
    end
    server --> Mongo
    server --> Redis
    server --> Catalog
    Mongo --> Deps
    Redis --> Deps
    Catalog --> Deps
    Deps --> Mount
    Mount --> Chi
```

## 2. Route groups (v2 API)

```mermaid
flowchart TB
    subgraph V2["/v2"]
        MountCatalog["MountCatalog\n/catalog"]
        MountFundingRate["MountFundingRate\n/fundingRate, ..."]
        MountOrderflow["MountOrderflow\n/volumeDelta, /cvd, /botTracker, ..."]
        MountOrderbook["MountOrderbook\n/bidAsk, /orderbook, ..."]
        MountLongsShort["MountLongsShort\n/topTraderAccounts, /globalAccounts,\n/netLongShort, /trueRetailLongShort, ..."]
        MountOpenInterest["MountOpenInterest\n/openInterest, /openInterestDelta,\n/anchoredOIDelta"]
    end
    V2 --> MountCatalog
    V2 --> MountFundingRate
    V2 --> MountOrderflow
    V2 --> MountOrderbook
    V2 --> MountLongsShort
    V2 --> MountOpenInterest
```

## 3. Request flow (indicator endpoints)

Typical flow for indicator endpoints (e.g. openInterest, topTraderAccounts): **Bind → Validate → Transform → Service → Redis + Mongo → Response**.

```mermaid
flowchart TB
    subgraph HTTP["HTTP layer"]
        Req["GET /v2/...?coin=&exchange=&timeframe=..."]
        Res["JSON response"]
    end

    subgraph Handler["Handler"]
        Bind["Bind (query → request struct)"]
        Validate["Validate (struct + rules)"]
        Transform["Transform (request → IndicatorQueryParams)"]
        CallSvc["Service.Get(ctx, params)"]
        ToResp["Map rows → response DTO\nWriteJSON"]
    end

    subgraph Validator["Validator package"]
        CatalogCheck["Catalog: exchange/coin allowed"]
        TimeRange["Time range (startTime, endTime, limit)"]
        SingleOrMulti["Single vs multi exchange"]
    end

    subgraph Service["Service layer"]
        PerEx["Per exchange (or parallel):"]
        RedisFetch["Redis: get data for range"]
        FindGaps["Find first missing timestamp"]
        MongoFetch["Mongo: fill gaps (if any)"]
        Merge["Merge Redis + Mongo"]
        Aggregate["Aggregate (if multi-exchange)\nLimit slice"]
    end

    subgraph Store["Store layer"]
        Redis["Redis Client"]
        Mongo["Mongo Client"]
    end

    Req --> Bind
    Bind --> Validate
    Validate --> CatalogCheck
    Validate --> TimeRange
    Validate --> SingleOrMulti
    Validate --> Transform
    Transform --> CallSvc
    CallSvc --> PerEx
    PerEx --> RedisFetch
    RedisFetch --> Redis
    RedisFetch --> FindGaps
    FindGaps --> MongoFetch
    MongoFetch --> Mongo
    MongoFetch --> Merge
    Merge --> Aggregate
    Aggregate --> ToResp
    ToResp --> Res
```

## 4. Data flow (Redis + Mongo merge)

Indicator data is read from Redis first; Mongo is used only to fill gaps.

```mermaid
sequenceDiagram
    participant Handler
    participant Service
    participant Redis
    participant Data as data (merge/aggregate)
    participant Mongo

    Handler->>Service: Get(ctx, params)
    Service->>Redis: Get*Data(ctx, exchange, symbol, timeframe, start, end)
    Redis-->>Service: redisRows
    Service->>Data: FindFirstMissing*(redisRows, start, end, interval)
    Data-->>Service: dbStart (first missing ts or nil)
    alt dbStart != nil
        Service->>Mongo: Get*Data(ctx, ..., dbStart, start, end)
        Mongo-->>Service: dbRows
        Service->>Data: Merge*(redisRows, dbRows)
    else no gaps
        Service->>Service: use redisRows only
    end
    Service->>Data: Aggregate* (if multi-exchange)
    Data-->>Service: merged rows
    Service-->>Handler: rows (sliced to limit)
```

## 5. Layer overview

```mermaid
flowchart TB
    subgraph External
        Client["HTTP Client"]
    end

    subgraph API["internal/api"]
        Routes["routes\nMount*"]
        Handler["handler\nBind → Validate → Transform\n→ Service → Response"]
        Service["service\nRedis + Mongo merge\nAggregate, limit"]
    end

    subgraph Shared
        Validator["validator\nRequest structs, catalog, time range"]
        Response["pkg/response\nDTOs, WriteJSON"]
        Constants["pkg/constants\nCatalogs, intervals, collections"]
    end

    subgraph Data["internal/data"]
        Merge["Merge*"]
        Aggregate["Aggregate*"]
        FindMissing["FindFirstMissing*"]
    end

    subgraph Store["internal/store"]
        Mongo["mongo\nPipelines, collections"]
        Redis["redis\nKeys, get*"]
    end

    Client <--> Routes
    Routes --> Handler
    Handler --> Validator
    Handler --> Service
    Handler --> Response
    Service --> Data
    Service --> Store
    Validator --> Constants
    Store --> Constants
```

## 6. File layout (high level)

| Layer      | Path                    | Role |
|-----------|--------------------------|------|
| Entry     | `cmd/server/main.go`     | Config, server.New, Start |
| Server    | `internal/server/`       | Mongo, Redis, Catalog, Deps, Chi, Mount |
| Routes    | `internal/api/routes/`   | Mount* per domain (deps → handler) |
| Handler   | `internal/api/handler/`  | HTTP → Bind/Validate/Transform → Service → response |
| Service   | `internal/api/service/`  | IndicatorQueryParams → Redis + Mongo → merge/aggregate |
| Validator | `internal/validator/`    | Request structs, Bind, Validate, Transform, catalog |
| Data      | `internal/data/`         | Merge*, Aggregate*, FindFirstMissing* |
| Store     | `internal/store/mongo/`, `internal/store/redis/` | DB and cache access |
| Config    | `internal/config/`       | Env (MONGO_URI, REDIS_*, PORT) |
| Catalog   | `internal/catalog/`      | Loader (requestType → exchange → coins) |
