APP_NAME=doodle_duel
BIN_DIR=gobin
BUILD_DIR=./bin
GO_FILES=$(shell find . -name '*.go' -not -path "./vendor/**")

run:
	@echo "Running the server"
	@go run cmd/api/main.go

test:
	@echo "Running tests"
	@go test -v ./...

build:
	@echo "Building the server"
	@mkdir -p ${BUILD_DIR}
	@go build -o ${BUILD_DIR}/${BIN_DIR} ./cmd/api/main.go
	@echo "Build complete"

clean:
	@echo "Cleaning"
	@rm -rf ${BUILD_DIR}
	@echo "Done"

migrate-up:
	@echo "Migrating up"
	@bash -c 'export $$(grep -v "^#" .env | tr -d "\r" | xargs) && GOOSE_DRIVER=postgres goose -dir ./migrations up'

migrate-down:
	@echo "Migrating down"
	@bash -c 'export $$(grep -v "^#" .env | tr -d "\r" | xargs) && GOOSE_DRIVER=postgres goose -dir ./migrations down'
