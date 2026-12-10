# Orbit — dev tasks. Nothing needs Go or Node on the host: every target
# runs in a pinned container (PKI Management's web-* targets used host npm;
# this one doesn't). Tool versions are pinned here on purpose.

# renovate: datasource=docker depName=golang
GO_IMAGE      ?= golang:1.27.5
# The tag follows nodejs.org's releases (Renovate moves it with CI's Node: renovate.json).
NODE_IMAGE    ?= node:24.22.2-alpine3.24
# renovate: datasource=go depName=github.com/air-verse/air
AIR_VERSION   ?= v1.67.4
# renovate: datasource=go depName=github.com/swaggo/swag
SWAG_VERSION  ?= v1.16.6
# renovate: datasource=github-releases depName=golangci/golangci-lint
LINT_VERSION  ?= v2.15.0
# renovate: datasource=go depName=golang.org/x/vuln
VULN_VERSION  ?= v1.10.0
# The tag follows @playwright/test in web/package.json (Renovate moves both: renovate.json).
PW_IMAGE      ?= mcr.microsoft.com/playwright:v1.65.1-noble
# renovate: datasource=docker depName=tomsquest/docker-radicale
RADICALE_IMAGE ?= tomsquest/docker-radicale:3.9.2.0

DOCKER_GO = docker run --rm \
	-v "$(CURDIR)":/src \
	-v orbit-go-cache:/root/.cache/go-build \
	-v orbit-go-modcache:/go/pkg/mod \
	-v orbit-go-bin:/go/bin \
	-w /src/api \
	-e GOFLAGS=-buildvcs=false \
	$(GO_IMAGE)

# node_modules live in a named volume so the container's Linux binaries never
# mix with the host's.
DOCKER_NODE = docker run --rm \
	-v "$(CURDIR)":/src \
	-v orbit-web-node-modules:/src/web/node_modules \
	-w /src/web \
	$(NODE_IMAGE)

DEV = docker compose -f compose.dev.yml

.PHONY: help go tidy build test vet lint fmt vuln swag crests web-check web-install web-lint web-typecheck web-test web-build check e2e dev dev-down dev-logs image release-image pull up up-build down logs set-version

help:            ## list the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | sed 's/:.*## /\t/'

## --- Go ---
go:              ## make go ARGS="version"
	$(DOCKER_GO) go $(ARGS)
tidy:            ## go mod tidy
	$(DOCKER_GO) go mod tidy
build:           ## go build ./...
	$(DOCKER_GO) go build ./...
test:            ## go test ./...
	$(DOCKER_GO) go test ./...
test-pg:         ## the API's tests on PostgreSQL (a throwaway postgres container)
	docker network create orbit-test-pg >/dev/null 2>&1 || true
	docker rm -f orbit-test-pg >/dev/null 2>&1 || true
	docker run -d --name orbit-test-pg --network orbit-test-pg -e POSTGRES_PASSWORD=pg -e POSTGRES_DB=orbit postgres:17-alpine >/dev/null
	for i in $$(seq 1 30); do docker exec orbit-test-pg pg_isready -U postgres >/dev/null 2>&1 && break; sleep 1; done
	docker run --rm --network orbit-test-pg -v "$(CURDIR)/api":/src -w /src -v orbit-go-modcache:/go/pkg/mod \
		-e ORBIT_TEST_POSTGRES='postgres://postgres:pg@orbit-test-pg:5432/orbit?sslmode=disable' $(GO_IMAGE) go test ./internal/api/ -count=1; \
		s=$$?; docker rm -f orbit-test-pg >/dev/null; exit $$s
vet:             ## go vet ./...
	$(DOCKER_GO) go vet ./...
fmt:             ## gofmt -w
	$(DOCKER_GO) gofmt -l -w .
lint:            ## golangci-lint (pinned, same as CI)
	$(DOCKER_GO) sh -c 'golangci-lint version 2>/dev/null | grep -q " $(patsubst v%,%,$(LINT_VERSION)) " || go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION); golangci-lint run ./...'
vuln:            ## govulncheck (pinned)
	$(DOCKER_GO) sh -c 'go install golang.org/x/vuln/cmd/govulncheck@$(VULN_VERSION) && govulncheck ./...'
swag:            ## regenerate the OpenAPI 3.1 description (api/docs: openapi.json / .yaml, committed)
	$(DOCKER_GO) sh -c 'go install github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) && swag init -g cmd/server/main.go -o docs --outputTypes json && (cd tools/openapi31 && go run . ../../docs/swagger.json ../../docs) && rm -f docs/swagger.json'

CRESTS ?= ../assets/orbit/ubonito-orbit
crests:          ## bake the developer-theme crests from the owner's pack (../assets)
	docker run --rm -v "$(CURDIR)/..":/w -w /w/$(notdir $(CURDIR)) python:3.12-slim sh -c 'pip -q install fonttools brotli && python scripts/bake-crests.py $(CRESTS)'

## --- Frontend ---
web-check:       ## lint, type-check, test and build the page (all of the below)
	$(DOCKER_NODE) sh -c 'npm ci --no-audit --no-fund >/dev/null && npm run lint && npm run typecheck && npm test && npm run build'
web-install:     ## npm ci
	$(DOCKER_NODE) npm ci --no-audit --no-fund
web-lint:        ## eslint
	$(DOCKER_NODE) npm run lint
web-typecheck:   ## vue-tsc
	$(DOCKER_NODE) npm run typecheck
web-test:        ## vitest
	$(DOCKER_NODE) npm test
web-build:       ## vite build
	$(DOCKER_NODE) npm run build

check: vet test web-lint web-typecheck web-test  ## what CI's Test workflow runs (minus lint)

## --- End to end ---
# A fresh image on a throwaway volume with throwaway secrets (never the dev
# stack's), a Radicale for the CalDAV test, then Playwright in its own image
# sharing the server's network (the page is http://localhost:8080, and the
# connected-apps test's own app on 127.0.0.1:18089 and the event-themes tests' shelf on :18090 are the server's localhost
# too), as the E2E workflow does. Everything it starts is removed afterwards,
# pass or fail. One file: E2E_SPEC=e2e/smoke.spec.ts.
E2E_ENV = -e GIN_MODE=debug -e DB_URL=/data/e2e-orbit.db \
	-e JWT_SECRET=e2e-jwt-secret-please-32-bytes-minimum!! \
	-e ORBIT_MASTER_KEY=e2e-master-key-please-32-bytes-minimum \
	-e ADMIN_USER=admin -e ADMIN_PASSWORD=admin123 \
	-e AUTH_RATE_BURST=50 -e AUTH_RATE_PER_MINUTE=600 -e APP_SERVERS=http://127.0.0.1:18089 \
	-e THEME_SHELF_URL=http://127.0.0.1:18090
E2E_WAIT = for i in $$(seq 1 30); do node -e "fetch(process.env.E2E_BASE_URL+\"/api/v1/readyz\").then(r=>process.exit(r.ok?0:1),()=>process.exit(1))" && break; sleep 1; done
E2E_CLEAN = docker rm -f orbit-e2e orbit-e2e-radicale >/dev/null 2>&1; docker volume rm orbit-e2e-data >/dev/null 2>&1; docker network rm orbit-e2e >/dev/null 2>&1; true
e2e:             ## Playwright against a freshly built image (as the E2E workflow)
	docker build --build-arg VERSION=$(VNUM) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_TIME=$(BUILD_TIME) -t orbit:e2e .
	@$(E2E_CLEAN)
	docker network create orbit-e2e >/dev/null
	docker run -d --name orbit-e2e-radicale --network orbit-e2e --network-alias radicale $(RADICALE_IMAGE) >/dev/null
	docker run -d --name orbit-e2e --network orbit-e2e -v orbit-e2e-data:/data $(E2E_ENV) orbit:e2e >/dev/null
	docker run --rm --network container:orbit-e2e \
		-v "$(CURDIR)/web":/web -v orbit-e2e-node-modules:/web/node_modules -w /web \
		-e CI=1 -e E2E_BASE_URL=http://localhost:8080 -e E2E_CALDAV_URL=http://radicale:5232 $(PW_IMAGE) \
		sh -c 'npm ci --no-audit --no-fund >/dev/null && $(E2E_WAIT) && npx playwright test $(E2E_SPEC)'; \
	s=$$?; [ $$s -eq 0 ] || docker logs --tail 50 orbit-e2e; \
	$(E2E_CLEAN); exit $$s

## --- Dev loop ---
dev:             ## API (air) + SPA (Vite), both live → http://localhost:5180
	$(DEV) up -d
dev-down:        ## stop the dev stack (the data volume stays)
	$(DEV) down
dev-logs:        ## follow the dev stack's logs
	$(DEV) logs -f

## --- Image / compose ---
VERSION    ?= $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --always --dirty 2>/dev/null || echo dev)
COMMIT     ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
# Override with REGISTRY=… on the command line to push elsewhere.
REGISTRY   ?= ghcr.io/joaoteixeira10/orbit
PLATFORMS  ?= linux/amd64,linux/arm64
VNUM       := $(patsubst v%,%,$(VERSION))

image:           ## build orbit:dev locally
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_TIME=$(BUILD_TIME) -t orbit:dev .

release-image:   ## multi-arch build + push (local fallback for the Build & Push workflow)
	docker buildx inspect orbit-builder >/dev/null 2>&1 || docker buildx create --name orbit-builder
	docker buildx build --builder orbit-builder --platform $(PLATFORMS) \
		--build-arg VERSION=$(VNUM) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(REGISTRY):v$(VNUM) -t $(REGISTRY):latest --push .

pull:            ## pull the published image
	docker compose pull
up:              ## start the production stack (compose.yml)
	docker compose up -d
up-build:        ## build from source and start (stamped from git)
	VERSION=$(VERSION) COMMIT=$(COMMIT) BUILD_TIME=$(BUILD_TIME) docker compose -f compose-build.yml up -d --build
down:            ## stop the production stack (the data volume stays)
	docker compose down
logs:            ## follow the server's log
	docker compose logs -f orbit

set-version:     ## bump every version marker: make set-version VERSION=0.2.0
	./scripts/set-version.sh $(VNUM)
