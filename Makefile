BIN_DIR := bin

.PHONY: all build conn antena test clean

all: build

build: bin/srccli bin/dstcli bin/sandbox

rebuild:
	@make clean && make build

# TODO: maybe use variants?
bin/srccli:
	go build -o $(BIN_DIR)/srccli ./src/cmd/srccli
	
bin/dstcli:
	go build -o $(BIN_DIR)/dstcli ./src/cmd/dstcli

bin/sandbox:
	go build -o $(BIN_DIR)/sandbox ./src/cmd/sandbox

## conn: run the client
## antena: run the server
## sanbox: cmd for sanbox run
srccli:
	go run ./src/cmd/srccli

dstcli:
	go run ./src/cmd/dstcli

sandbox:
	go run ./src/cmd/sandbox
# 

## test: run all tests
test:
	go test ./...

clean:
	rm -rf $(BIN_DIR)