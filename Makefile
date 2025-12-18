.PHONY: run build test docker-build

run:
	LOGSERVICE_DATABASE_URL="postgres://user:password@localhost:5432/logs?sslmode=disable" go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test -v -race ./...

docker-build:
	docker build -t log-service:latest -f deploy/Dockerfile .