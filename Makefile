.PHONY: lint test

lint:
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8 run ./...

test:
	go test ./... --cover

