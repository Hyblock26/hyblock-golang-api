# Build stage
FROM public.ecr.aws/docker/library/golang:1.24.0-bullseye

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# Runtime stage
FROM public.ecr.aws/docker/library/golang:1.24.0-bullseye

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /server .

EXPOSE 5000

# Config via env: MONGO_URI (required), REDIS_HOST, REDIS_PORT, REDIS_PASS, PORT
ENV PORT=5000

ENTRYPOINT ["/app/server"]
