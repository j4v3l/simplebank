DB_URL ?= postgresql://root:secret@localhost:5432/simple_bank?sslmode=disable
MIGRATE := go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
MOCKGEN := go run go.uber.org/mock/mockgen@v0.6.0

up:
	docker compose up --build

down:
	docker compose down

# Optional standalone services for running the Go API on the host.
network:
	docker network create bank-network

postgres:
	docker run --name postgres --network bank-network -p 127.0.0.1:5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:19.0-trixie

mysql:
	docker run --name mysql8 -p 127.0.0.1:3306:3306 -e MYSQL_ROOT_PASSWORD=secret -d mysql:8

createdb:
	docker exec postgres createdb --username=root --owner=root simple_bank

dropdb:
	docker exec postgres dropdb --username=root simple_bank

migrateup:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose up

migrateup1:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose up 1

migratedown:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose down

migratedown1:
	$(MIGRATE) -path db/migration -database "$(DB_URL)" -verbose down 1

new_migration:
	$(MIGRATE) create -ext sql -dir db/migration -seq $(name)

db_docs:
	dbdocs build doc/db.dbml

db_schema:
	dbml2sql --postgres -o doc/schema.sql doc/db.dbml

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0 generate

# Use a caller-supplied test database or create a disposable one in Compose.
test:
ifdef DB_SOURCE
	go test -count=1 -cover -short ./...
else
	@set -eu; \
	db="simple_bank_test_$$$$"; \
	docker compose exec -T postgres createdb -U root "$$db"; \
	trap 'docker compose exec -T postgres dropdb -U root "$$db"' EXIT; \
	export DB_SOURCE="postgresql://root:secret@127.0.0.1:5432/$$db?sslmode=disable"; \
	$(MIGRATE) -path db/migration -database "$$DB_SOURCE" up; \
	go test -count=1 -cover -short ./...
endif

server:
	go run .

mock:
	$(MOCKGEN) -package mockdb -destination db/mock/store.go github.com/techschool/simplebank/db/sqlc Store
	$(MOCKGEN) -package mockwk -destination worker/mock/distributor.go github.com/techschool/simplebank/worker TaskDistributor

proto:
	protoc --proto_path=proto --go_out=pb --go_opt=paths=source_relative \
	--go-grpc_out=pb --go-grpc_opt=paths=source_relative \
	--grpc-gateway_out=pb --grpc-gateway_opt=paths=source_relative \
	--openapiv2_out=doc/swagger --openapiv2_opt=allow_merge=true,merge_file_name=simple_bank \
	proto/*.proto

evans:
	evans --host localhost --port 9090 -r repl

redis:
	docker run --name redis -p 127.0.0.1:6379:6379 -d redis:8.12.2-trixie

.PHONY: up down network postgres mysql createdb dropdb migrateup migratedown migrateup1 migratedown1 new_migration db_docs db_schema sqlc test server mock proto evans redis
