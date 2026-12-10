DB_URL=postgres://admin:password@0.0.0.0:5432/ilmarinen?sslmode=disable
PROTO_FILES := $(wildcard proto/ilmarinen/v1/*.proto)

.PHONY: test database-up database-down migrate-up migrate-down gen


default: 
	$(MAKE) fmt
	$(MAKE) tidy
	$(MAKE) lint
	$(MAKE) test

test:
	go test ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

lint:
	go vet ./...

database-up:
	docker compose up -d postgres

kafka-up:
	docker compose up -d kafka

database-down:
	docker compose down postgres

kafka-down:
	docker compose down kafka

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

gen: 
	protoc \
		--proto_path=proto \
		--go_out=. \
		--go_opt=module=ilmarinen \
		--go-grpc_out=. \
		--go-grpc_opt=module=ilmarinen \
		$(PROTO_FILES)