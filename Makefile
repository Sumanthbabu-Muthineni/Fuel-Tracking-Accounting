.PHONY: build-server build-worker build run-server run-worker docker-up docker-down clean test

build-server:
	go build -o bin/server ./cmd/server

build-worker:
	go build -o bin/worker ./cmd/worker

build: build-server build-worker

run-server:
	go run ./cmd/server

run-worker:
	go run ./cmd/worker

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

clean:
	rm -rf bin/
	docker-compose down -v

test:
	go test -v ./...

deps:
	go mod download
	go mod tidy

worker-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/worker-linux ./cmd/worker

worker-windows:
	GOOS=windows GOARCH=amd64 go build -o bin/worker.exe ./cmd/worker

lambda-build:
	cd lambda && ./build.sh

lambda-deploy:
	cd lambda && sam deploy

lambda-logs:
	sam logs -n diesel-tracking-api --stack-name diesel-tracking-stack --tail
