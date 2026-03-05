# Redis-like KV Store in Go

[English](README.md) | [Português (BR)](README.pt-BR.md)

In-memory key-value database inspired by Redis, implemented in Go. The project exposes a TCP server with text commands, TTL support, optional AOF persistence, and integration tests.

## Overview

This project includes:

- in-memory storage with `map[string]*Item`
- thread-safe concurrent operations with `sync.RWMutex`
- key expiration (TTL) with background cleanup
- optional persistence through Append-Only File (AOF)
- TCP server and interactive CLI client

## Main Features

- Simple and fast in-memory storage.
- Thread-safe behavior for multiple concurrent connections.
- TTL support with `EXPIRE`, `TTL`, `PERSIST`.
- Optional AOF persistence with replay at startup.
- Simple text protocol (one command per line).
- 11 implemented commands: `SET`, `GET`, `DEL`, `EXPIRE`, `TTL`, `PERSIST`, `KEYS`, `EXISTS`, `PING`, `INFO`, `QUIT`.
- Dependency Injection with Google Wire.
- `context.Context` usage across the execution flow.

## Project Architecture

The architecture is modularized into internal layers:

1. Entry points
- `cmd/server/main.go`: initializes the TCP server.
- `cmd/client/main.go`: interactive CLI client for manual testing.

2. Container/DI
- `internal/container/wire.go`: dependency injection definitions.
- `internal/container/wire_gen.go`: Wire-generated code.
- `internal/container/providers.go`: container structure.

3. Adapter/Protocol
- `internal/handler/tcp_handler.go`: manages TCP connections.
- `internal/protocol/parser.go`: parses commands and formats responses.

4. Services (application rules)
- `internal/services/command_handler.go`: executes commands.
- `internal/services/stats.go`: builds the `INFO` metrics block.

5. Infrastructure
- `internal/storage/storage.go`: in-memory storage + TTL/cleanup.
- `internal/persistence/aof.go`: command append/replay in file.

6. Domain contracts
- `internal/repository/keyvalue.go`: storage interface.
- `internal/repository/persistence.go`: persistence interface.
- `internal/models/entities.go`: `Item` entity.
- `internal/command/command.go`: accepted command types.

## Request Flow

Example for `SET user:1 Alice`:

1. Client sends a TCP line to the server.
2. `TCPHandler` reads the line and calls the parser.
3. `Parser` validates command and arguments.
4. `CommandHandler` executes it on storage.
5. If AOF is enabled and it is a write command, it is persisted to file.
6. Server returns text (`OK`, value, `ERR ...`, etc).

## Supported Commands

| Command | Example | Return |
|---|---|---|
| `SET <key> <value>` | `SET user:1 Alice` | `OK` |
| `GET <key>` | `GET user:1` | value or `nil` |
| `DEL <key> [key ...]` | `DEL user:1 user:2` | number removed |
| `EXPIRE <key> <seconds>` | `EXPIRE user:1 60` | `OK` or error |
| `TTL <key>` | `TTL user:1` | remaining seconds or `-1` |
| `PERSIST <key>` | `PERSIST user:1` | `OK` or error |
| `KEYS <pattern>` | `KEYS user:*` | keys separated by space |
| `EXISTS <key> [key ...]` | `EXISTS user:1 no-key` | existing count |
| `PING [message]` | `PING` / `PING hello` | `PONG` or `hello` |
| `INFO` | `INFO` | multi-line metrics block |
| `QUIT` | `QUIT` | `OK` and closes connection |

## Protocol

Simple text protocol, one command per line:

- command: `COMMAND arg1 arg2\n`
- success response: `OK\n`
- value response: `value\n`
- missing key: `nil\n`
- error: `ERR message\n`
- integer: `123\n`

## Requirements

- Go 1.25.x (project defined in `go.mod` as `go 1.25.5`)
- Docker Desktop (optional, for containerization)

## Installation

```bash
git clone <REPOSITORY_URL>
cd redis-like
go mod download
```

## Build (Standard Go)

Server build:

```bash
go build ./cmd/server
```

Client build:

```bash
go build ./cmd/client
```

This generates executables in the current directory (`server`/`client`, or `server.exe`/`client.exe` on Windows).

If you want organized output, use `-o` (for example: `-o bin/server`).

## Run

### Server (without AOF)

```bash
go run ./cmd/server --port 6379
```

### Server (with AOF)

```bash
go run ./cmd/server --port 6379 --aof --aof-file data.aof
```

Or, after build:

```bash
./server --port 6379 --aof --aof-file data.aof
```

## CLI Client

The client is interactive and receives `host:port` as an argument.

Run:

```bash
go run ./cmd/client localhost:6379
```

Or, after build:

```bash
./client localhost:6379
```

Then type commands in the terminal:

```text
PING
SET user:1 Alice
GET user:1
QUIT
```

## Tests

Run all:

```bash
go test ./... -v
```

Run server only:

```bash
go test ./cmd/server -v
```

Run storage only:

```bash
go test ./internal/storage -v
```

## Manual Test with Netcat

```bash
# terminal 1
go run ./cmd/server --port 6379

# terminal 2
echo "PING" | nc localhost 6379
echo "SET mykey myvalue" | nc localhost 6379
echo "GET mykey" | nc localhost 6379
```

## AOF Persistence

When enabled with `--aof`, write commands are appended to file.
At startup, the server replays this file to rebuild state.

Persisted commands: `SET`, `DEL`, `EXPIRE`, `PERSIST`.

Example AOF file:

```text
SET user:1 Alice
EXPIRE user:1 60
DEL old:key
```

## Docker

### docker compose

The project uses `docker-compose.yml` with:

- build pointing to `Dockerfile`
- bind mount `./data:/app/data`
- server running with `--aof --aof-file /app/data/data.aof`

Start:

```bash
docker compose up --build -d
```

Stop:

```bash
docker compose down
```

### direct docker build

```bash
docker build -f Dockerfile -t redis-like-go:latest .
```

## Directory Structure

```text
.
├── cmd/
│   ├── client/
│   │   └── main.go
│   └── server/
│       ├── integration_test.go
│       └── main.go
├── internal/
│   ├── command/
│   ├── container/
│   ├── handler/
│   ├── models/
│   ├── persistence/
│   ├── protocol/
│   ├── repository/
│   ├── services/
│   └── storage/
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── go.sum
```

## Thread Safety and Concurrency

- `Storage` protects the `map` with `sync.RWMutex`.
- Reads use `RLock`, writes use `Lock`.
- Each TCP connection runs in a separate goroutine.
- Expiration cleanup runs in a dedicated goroutine.
- `Stats` uses atomics for counters.

## Current Limitations

- Does not implement binary RESP protocol (line-based plain text only).
- Does not implement advanced data types (lists, sets, hashes).
- Does not implement clustering, pub/sub, ACL, transactions.
- Behavior follows the current implementation, not 100% official Redis behavior.

## Regenerate Wire

If you change `internal/container/wire.go`:

```bash
go generate ./internal/container
```

or

```bash
go run github.com/google/wire/cmd/wire ./internal/container
```

## License
Educational project!
