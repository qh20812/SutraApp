SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c

COMPOSE ?= docker compose
COMPOSE_TEST ?= $(COMPOSE) -f docker-compose.test.yml
TEST_MONGO_URI ?= mongodb://127.0.0.1:27018/sutraapp_test?replicaSet=rs0&directConnection=true
TEST_MEILI_URL ?= http://127.0.0.1:7701
TEST_SMTP_HOST ?= 127.0.0.1
TEST_SMTP_PORT ?= 1026

.PHONY: dev up down logs wait-healthy seed test-unit test-integration test-e2e lint build backup reindex

dev:
	node dev.mjs

up:
	$(COMPOSE) up -d --build
	bash scripts/wait-healthy.sh

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f --tail=200

wait-healthy:
	bash scripts/wait-healthy.sh

seed:
	$(COMPOSE) exec server /app/server seed

test-unit:
	cd server && go test ./...
	cd web && npm run test:unit --if-present
	cd web && npm run test:contrast --if-present

test-integration:
	$(COMPOSE_TEST) up -d --wait
	@status=0; \
	( cd server && \
		TEST_MONGO_URI="$(TEST_MONGO_URI)" \
		TEST_MEILI_URL="$(TEST_MEILI_URL)" \
		TEST_SMTP_HOST="$(TEST_SMTP_HOST)" \
		TEST_SMTP_PORT="$(TEST_SMTP_PORT)" \
		go test -tags=integration ./test/integration/... ) || status=$$?; \
	$(COMPOSE_TEST) down -v; \
	exit $$status

test-e2e:
	cd web && npm run test:e2e

lint:
	@files=$$(cd server && gofmt -l .); \
	if [ -n "$$files" ]; then echo "gofmt cần chạy trên:"; echo "$$files"; exit 1; fi
	cd server && go vet ./...
	cd web && npm run lint
	cd web && npx tsc --noEmit

build:
	cd server && go build ./...
	cd web && npm run build

backup:
	bash scripts/backup.sh

reindex:
	$(COMPOSE) exec server /app/server reindex
