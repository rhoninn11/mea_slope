BIN_DIR := bin

.PHONY: all build conn antena clean

all: build

build: bin/antena bin/conn

bin/antena:
	go build -o $(BIN_DIR)/antena ./cmd/antena

bin/conn:
	go build -o $(BIN_DIR)/conn ./cmd/conn

## conn: run the client
conn:
	go run ./cmd/conn

## antena: run the server
antena:
	go run ./cmd/antena

clean:
	rm -rf $(BIN_DIR)