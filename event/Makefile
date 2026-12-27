.PHONY: build run migrate test vet fmt

ifeq ($(OS),Windows_NT)
	EXE := .exe
endif

build:
	go build -o event-server$(EXE) ./cmd

run:
	go run ./cmd

migrate:
	go run ./cmd/migrate

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...
