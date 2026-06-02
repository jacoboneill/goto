APP=url_shortner

.PHONY: sqlc lint build run clean

sqlc:
	docker run --rm -v ./sqlc.yaml:/src/sqlc.yaml -v ./internal/db:/src/internal/db -w /src sqlc/sqlc generate

lint:
	docker build --target lint --output type=cacheonly .

build:
	docker build -t $(APP) .

run: build
	docker run --rm -v ./data:/data -p 8000:8000 $(APP)

clean:
	docker rmi $(APP)
