FROM sqlc/sqlc AS sqlc
WORKDIR /src

COPY ./sqlc.yaml .
COPY ./internal/db ./internal/db

RUN ["/workspace/sqlc", "generate"]

FROM golangci/golangci-lint:latest AS lint
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=sqlc /src/internal/db/*.go ./internal/db
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/golangci-lint \
    golangci-lint run ./...

FROM lint AS build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /bin/server ./cmd/server

FROM scratch
COPY --from=build /bin/server /bin/url_shortner
CMD ["/bin/url_shortner"]
