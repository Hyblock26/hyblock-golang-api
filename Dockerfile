# Build stage
FROM public.ecr.aws/docker/library/golang:1.24.0-bullseye AS builder

WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.version=${VERSION}" -o /server ./cmd/server/main.go

# Runtime stage
FROM public.ecr.aws/docker/library/golang:1.24.0-bullseye

WORKDIR /app

COPY --from=builder /server .

EXPOSE 5000

# Config via env: MONGO_URI (required), REDIS_HOST, REDIS_PORT, REDIS_PASS, PORT
ENV PORT=5000

ENTRYPOINT ["/app/server"]
