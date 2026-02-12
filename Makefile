SHELL := /bin/bash
ENV_FILE := .env

.PHONY: lint test clean run build all swagger

ifndef GOPATH
GOPATH := $(shell go env GOPATH)
export GOPATH
endif

VERSION := $(shell sed -n 's/.*\/\/[[:space:]]*v\([0-9][0-9.]*\).*/v\1/p' go.mod | head -n 1)
export VERSION

$(GOPATH)/bin/golint:
	go install golang.org/x/lint/golint@v0.0.0-20201208152925-83fdc39ff7b5

lint: $(GOPATH)/bin/golint
	$(GOPATH)/bin/golint -set_exit_status ./...

test:
	go test ./...

bin/main:
	go mod download
	CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.version=$(VERSION)" -o coinscreener ./cmd/server/main.go

clean:
	rm -f coinscreener

swagger:
	$(GOPATH)/bin/swag init -g cmd/server/main.go --parseDependency --parseInternal -o docs
	@bash scripts/patch-swagger-security.sh

run:
	source $(ENV_FILE) && go run cmd/server/main.go

build: bin/main
	docker build -f Dockerfile -t coin-screener-tool:$(VERSION) .

all: build
