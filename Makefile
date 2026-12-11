BIN_DIR := bin

.PHONY: all build conn antena test clean

all: build

build: bin/antena bin/conn

# TODO: maybe use variants?
bin/antena:
	go build -o $(BIN_DIR)/antena ./cmd/antena

bin/conn:
	go build -o $(BIN_DIR)/conn ./cmd/conn

## conn: run the client
## antena: run the server
## sanbox: cmd for sanbox run
conn:
	go run .src/cmd/conn

antena:
	go run ./src/cmd/antena

sandbox:
	go run ./src/cmd/sandbox
# 

## test: run all tests
test:
	go test ./...

clean:
	rm -rf $(BIN_DIR)