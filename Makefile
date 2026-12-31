.PHONY: test fmt lint e2e build clean up down

test:
	go test ./...

fmt:
	gofmt -w .

lint:
	go vet ./...

e2e:
	AWS_ENDPOINT_URL=http://localhost:4566 go test -tags e2e -v -count=1 ./e2e/

# Cross-compiles on the host, so no container is needed to build.
LAMBDA_GOARCH ?= arm64
export LAMBDA_GOARCH

build:
	@for dir in lambda/* internal/mockserver; do \
		echo "building $${dir##*/}"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$(LAMBDA_GOARCH) go build -o lambda-build/$${dir##*/}/bootstrap ./$$dir || exit 1; \
	done

clean:
	rm -rf lambda-build/

up: build
	docker compose up --build

down:
	docker compose down
