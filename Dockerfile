FROM sqlc/sqlc AS sqlc
WORKDIR /src
COPY ./sqlc.yaml .
COPY ./internal/db ./internal/db
RUN ["/workspace/sqlc", "generate"]

# --

FROM golang:1.26.3-alpine AS package-download
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

# --

FROM golangci/golangci-lint:latest AS lint
WORKDIR /src
COPY . .
COPY --from=sqlc /src/internal/db/*.go ./internal/db
COPY --from=package-download /go/pkg/mod /go/pkg/mod
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/golangci-lint \
    golangci-lint run ./...

# --

FROM golang:1.26.3-alpine AS test
WORKDIR /src
COPY . .
COPY --from=sqlc /src/internal/db/*.go ./internal/db
COPY --from=package-download /go/pkg/mod /go/pkg/mod
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go test ./...

# --

FROM test AS build
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /bin/server ./cmd/server

FROM scratch
COPY --from=build /bin/server /bin/goto
CMD ["/bin/goto"]
