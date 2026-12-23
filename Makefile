.PHONY: dev up down logs build-control-plane build-agent build-cli build-dashboard test-control-plane test-agent test-dashboard fmt lint migrate-up migrate-down

dev:
	docker-compose up --build

up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

build-control-plane:
	cd control-plane && go build -o ../bin/control-plane ./cmd/server

build-agent:
	cd agent && go build -o ../bin/agent ./cmd/agent

build-cli:
	cd cli && go build -o ../bin/hostd ./cmd/hostd

build-dashboard:
	cd apps/dashboard && npm install && npm run build

test-control-plane:
	cd control-plane && go test ./...

test-agent:
	cd agent && go test ./...

test-dashboard:
	cd apps/dashboard && npm run test

fmt:
	cd control-plane && go fmt ./...
	cd agent && go fmt ./...
	cd cli && go fmt ./...

lint:
	cd apps/dashboard && npm run lint

migrate-up:
	cd control-plane && go run ./cmd/server migrate up

migrate-down:
	cd control-plane && go run ./cmd/server migrate down
