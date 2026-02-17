SHELL := /bin/bash
ENV_FILE := .env

.PHONY: lint clean run build all swagger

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

clean:
	rm -f professional-api

swagger:
	$(GOPATH)/bin/swag init -g cmd/server/main.go --parseDependency --parseInternal -o docs
	@bash scripts/patch-swagger-security.sh

run:
	source $(ENV_FILE) && go run cmd/server/main.go

build:
	docker build -f Dockerfile --build-arg VERSION=$(VERSION) -t professional-api:$(VERSION) .

all: build
