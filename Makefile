BINARY := pure-mock
LOG_DIR := ./log
MOCK_PID_FILE := ./mock.pid

export

.PHONY: build test clean run fmt vet help

build:
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/mock

test: build
	mkdir -p $(LOG_DIR)
	./$(BINARY) run --test-data &> $(LOG_DIR)/mock.log & echo $$! > $(MOCK_PID_FILE)
	sleep 5
	go test ./... | tee $(LOG_DIR)/tests.log; \
	kill $$(cat $(MOCK_PID_FILE)) 2>/dev/null || true; \
	rm -f $(MOCK_PID_FILE)

run: build
	./$(BINARY) run --test-data

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY) $(MOCK_PID_FILE)
	rm -rf $(LOG_DIR)

help:
	@echo "Available targets:"
	@echo "  build   Build the mock server binary"
	@echo "  test    Run all tests (starts mock server automatically)"
	@echo "  run     Start the mock server with test data"
	@echo "  fmt     Format Go source files"
	@echo "  vet     Run go vet"
	@echo "  clean   Remove build artifacts and logs"
	@echo "  help    Show this help message"