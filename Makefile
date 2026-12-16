include .env
export

MIGRATIONS_PATH:=./cmd/migrate/migrations

.PHONY:test
test:
	@go test -v ./...
.PHONY:migrations
migrations:
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

.PHONY:migrate-up
migrate-up:
	@migrate -path=$(MIGRATIONS_PATH) -database=$(DB_MIGRATOR_ADDR) up

.PHONY:migrate-down
migrate-down:
	@migrate -path=$(MIGRATIONS_PATH) -database=$(DB_MIGRATOR_ADDR) down $(filter-out $@,$(MAKECMDGOALS))

.PHONY:seed
seed:
	@go run cmd/migrate/seed/main.go

.PHONY:gen-docs
gen-docs:
	swag init -g main.go -d cmd/api,internal/store
	
.PHONY:run
run:
	@air

.PHONY: start
start:
	@go run ./cmd/api
%:
	@:	