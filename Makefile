run:
	go run -tags noasm ./cmd/api

build:
	go build -tags noasm -o api ./cmd/api

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

owner:
	go run -tags noasm ./cmd/owner