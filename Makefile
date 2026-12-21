BINARY := pure-mock
.PHONY: build test clean run fmt vet help

build:
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/mock

test:
	go test ./...

run: build
	./$(BINARY) run

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY)

help:
	@echo "Available targets:"
	@echo "  build   Build the mock server binary"
	@echo "  test    Run all tests"
	@echo "  run     Start an empty mock server"
	@echo "  fmt     Format Go source files"
	@echo "  vet     Run go vet"
	@echo "  clean   Remove build artifacts and logs"
	@echo "  help    Show this help message"