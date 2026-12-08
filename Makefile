# Backend-only targets. The full workflow (frontend + backend) lives in ../Makefile.
#
#   make run     start the Go server on :8080 (API, voices, WebSocket)
#   make build   build the binary (sprechzeit[.exe], for deploying)
#   make test    go vet + go test
#   make assets  generate missing voice previews and greetings, then exit
#
# The frontend runs separately on :8081 (cd ../front && make run) and proxies to :8080.

ifeq ($(OS),Windows_NT)
  BIN := sprechzeit.exe
else
  BIN := sprechzeit
endif

PORT ?= 8080

.PHONY: build run test assets

build:
	go build -trimpath -ldflags "-s -w" -o $(BIN) .

run:
	PORT=$(PORT) go run .

test:
	go vet ./... && go test ./...

assets:
	go run . --assets-only
