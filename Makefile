# Backend-only targets. The full workflow (frontend + backend) lives in ../Makefile.

ifeq ($(OS),Windows_NT)
  BIN := sprechzeit.exe
else
  BIN := sprechzeit
endif

.PHONY: build run test assets

build:
	go build -trimpath -ldflags "-s -w" -o $(BIN) .

run: build
	./$(BIN)

test:
	go vet ./... && go test ./...

assets:
	go run . --assets-only
