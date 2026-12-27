.PHONY: up down test vet build smoke fmt-check

up:
	docker compose up --build

down:
	docker compose down

test:
	cd backend && go test ./...

vet:
	cd backend && go vet ./...

fmt-check:
	cd backend && test -z "$$(gofmt -l .)"

build:
	cd backend && go build ./...
	cd frontend && npm run build

smoke:
	python3 scripts/smoke_test.py http://127.0.0.1:8080
