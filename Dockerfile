# check=skip=InvalidDefaultArgInFrom
# args: passed via Makefile to pin versions of images
ARG SQLC_VERSION
ARG GOLANG_VERSION
ARG GOLANGCI_LINT_VERSION

# sqlc: sqlc code generation step
FROM sqlc/sqlc:${SQLC_VERSION} AS sqlc
WORKDIR /src
COPY ./sqlc.yaml .
COPY ./internal/db ./internal/db
RUN ["/workspace/sqlc", "generate"]

# deps: download modules and precompile heavy dependencies
FROM golang:${GOLANG_VERSION} AS deps
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && CGO_ENABLED=0 go build std modernc.org/sqlite

# lint: static analysis with golangci-lint
FROM golangci/golangci-lint:${GOLANGCI_LINT_VERSION} AS lint
WORKDIR /src
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY . .
COPY --from=sqlc /src/internal/db/*.go ./internal/db
RUN golangci-lint run ./...

# test: run test suite
FROM deps AS test
WORKDIR /src
COPY . .
COPY --from=sqlc /src/internal/db/*.go ./internal/db
RUN CGO_ENABLED=0 go test ./...

# build: compile static server binary
FROM test AS build
RUN CGO_ENABLED=0 go build -o /bin/server ./cmd/server

# run: final minimal image
FROM scratch AS run
COPY --from=build /bin/server /bin/goto
CMD ["/bin/goto"]
