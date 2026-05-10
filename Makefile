.PHONY: build run test cover lint fmt tidy docker

build:
	go build -o bin/shortn ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	go vet ./...
	test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)

fmt:
	gofmt -w .

tidy:
	go mod tidy

docker:
	docker build -t shortn:latest .
