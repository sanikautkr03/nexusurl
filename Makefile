SHELL := /bin/sh
LOCAL_BIN := $(CURDIR)/.tools/go/bin:$(CURDIR)/.tools/node-v22.12.0-darwin-arm64/bin:$(CURDIR)/.tools/python/bin:$(CURDIR)/.tools/bin
PATH := $(LOCAL_BIN):$(PATH)
PYTHON ?= python3.12
GOCACHE := $(CURDIR)/.tools/go-cache
GOPATH := $(CURDIR)/.tools/go-path
NPM_CONFIG_CACHE := $(CURDIR)/.tools/npm-cache
export PATH GOCACHE GOPATH NPM_CONFIG_CACHE

.PHONY: setup migrate seed test lint docker-up docker-down load-test format

setup:
	@for mod in apps/gateway apps/auth-service apps/url-service apps/redirect-service apps/analytics-service; do \
		if [ -f "$$mod/go.mod" ]; then (cd "$$mod" && go mod download); fi; \
	done
	@if [ -f apps/ai-service/requirements.txt ]; then $(PYTHON) -m pip install -r apps/ai-service/requirements.txt; fi
	@if [ -f apps/dashboard/package.json ]; then cd apps/dashboard && npm install; fi

migrate:
	@find migrations -name '*.up.sql' -print | sort

seed:
	@find scripts -name '*seed*' -perm -111 -print

test:
	@for mod in apps/gateway apps/auth-service apps/url-service apps/redirect-service apps/analytics-service; do \
		if [ -f "$$mod/go.mod" ]; then (cd "$$mod" && go test ./...); fi; \
	done
	@if find apps/ai-service/tests -name 'test_*.py' -print -quit | grep -q .; then cd apps/ai-service && $(PYTHON) -m pytest; fi
	@if [ -f apps/dashboard/package.json ]; then cd apps/dashboard && npm test; fi

lint:
	@for mod in apps/gateway apps/auth-service apps/url-service apps/redirect-service apps/analytics-service; do \
		if [ -f "$$mod/go.mod" ]; then (cd "$$mod" && go vet ./...); fi; \
	done
	@if [ -f apps/dashboard/package.json ]; then cd apps/dashboard && npm run lint; fi

integration:
	@echo "Running integration tests against $${GATEWAY_URL:-http://localhost:8080}"
	@GATEWAY_URL=$${GATEWAY_URL:-http://localhost:8080} go test -tags=integration ./tests/integration

docker-up:
	docker compose up --build

docker-down:
	docker compose down

load-test:
	@find tests/load -name '*.js' -print -exec k6 run {} \;

format:
	@for mod in apps/gateway apps/auth-service apps/url-service apps/redirect-service apps/analytics-service; do \
		if [ -f "$$mod/go.mod" ]; then (cd "$$mod" && gofmt -w .); fi; \
	done
	@if [ -f apps/dashboard/package.json ]; then cd apps/dashboard && npm run format; fi
