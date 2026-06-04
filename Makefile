APP = goto
SQLC_VERSION ?= 1.31.1
GOLANG_VERSION ?= 1.26.4-alpine
GOLANGCI_LINT_VERSION ?= v2.12.2-alpine

.PHONY: sqlc lint test build run clean

sqlc:
	docker run --rm -v ./sqlc.yaml:/src/sqlc.yaml -v ./internal/db:/src/internal/db -w /src sqlc/sqlc:$(SQLC_VERSION) generate

lint:
	docker build --build-arg SQLC_VERSION=$(SQLC_VERSION) --build-arg GOLANG_VERSION=$(GOLANG_VERSION) --build-arg GOLANGCI_LINT_VERSION=$(GOLANGCI_LINT_VERSION) --target lint --output type=cacheonly .

test:
	docker build --build-arg SQLC_VERSION=$(SQLC_VERSION) --build-arg GOLANG_VERSION=$(GOLANG_VERSION) --build-arg GOLANGCI_LINT_VERSION=$(GOLANGCI_LINT_VERSION) --no-cache-filter=test --target test --output type=cacheonly .

build:
	docker build --build-arg SQLC_VERSION=$(SQLC_VERSION) --build-arg GOLANG_VERSION=$(GOLANG_VERSION) --build-arg GOLANGCI_LINT_VERSION=$(GOLANGCI_LINT_VERSION) -t $(APP) .

run: build
	docker run --rm -v ./data:/data -p 8000:8000 $(APP)

clean:
	docker rmi $(APP)
