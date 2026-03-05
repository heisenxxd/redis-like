# Redis-like KV Store em Go

[English](README.md) | [Português (BR)](README.pt-BR.md)

Banco de dados key-value in-memory, inspirado no Redis, implementado em Go. O projeto expoe um servidor TCP com comandos em texto, suporte a TTL, persistencia opcional em AOF e testes de integracao.

## Visao geral

Este projeto implementa:

- armazenamento em memoria com `map[string]*Item`
- operacoes concorrentes thread-safe com `sync.RWMutex`
- expiracao de chaves (TTL) com cleanup em background
- persistencia opcional via Append-Only File (AOF)
- servidor TCP e cliente CLI interativo

## Caracteristicas principais

- In-memory storage simples e rapido.
- Thread-safe para multiplas conexoes concorrentes.
- TTL com `EXPIRE`, `TTL`, `PERSIST`.
- Persistencia AOF opcional com replay no startup.
- Protocolo texto simples (uma linha por comando).
- 11 comandos implementados: `SET`, `GET`, `DEL`, `EXPIRE`, `TTL`, `PERSIST`, `KEYS`, `EXISTS`, `PING`, `INFO`, `QUIT`.
- Dependency Injection com Google Wire.
- Uso de `context.Context` no fluxo de execucao.

## Arquitetura do projeto

A arquitetura e modularizada em camadas internas:

1. Entry points
- `cmd/server/main.go`: inicializa o servidor TCP.
- `cmd/client/main.go`: cliente CLI interativo para testes manuais.

2. Container/DI
- `internal/container/wire.go`: definicao de injecao.
- `internal/container/wire_gen.go`: codigo gerado pelo Wire.
- `internal/container/providers.go`: estrutura do container.

3. Adapter/Protocol
- `internal/handler/tcp_handler.go`: gerencia conexoes TCP.
- `internal/protocol/parser.go`: parse de comandos e formatacao de respostas.

4. Services (regras de aplicacao)
- `internal/services/command_handler.go`: executa comandos.
- `internal/services/stats.go`: gera bloco de metricas do `INFO`.

5. Infrastructure
- `internal/storage/storage.go`: armazenamento em memoria + TTL/cleanup.
- `internal/persistence/aof.go`: append/replay de comandos em arquivo.

6. Domain contracts
- `internal/repository/keyvalue.go`: interface do storage.
- `internal/repository/persistence.go`: interface de persistencia.
- `internal/models/entities.go`: entidade `Item`.
- `internal/command/command.go`: tipos de comando aceitos.

## Fluxo de uma requisicao

Exemplo para `SET user:1 Alice`:

1. Cliente envia linha TCP para o servidor.
2. `TCPHandler` le a linha e chama o parser.
3. `Parser` valida comando e argumentos.
4. `CommandHandler` executa no storage.
5. Se AOF estiver habilitado e for comando de escrita, persiste no arquivo.
6. Servidor responde texto (`OK`, valor, `ERR ...`, etc).

## Comandos suportados

| Comando | Exemplo | Retorno |
|---|---|---|
| `SET <key> <value>` | `SET user:1 Alice` | `OK` |
| `GET <key>` | `GET user:1` | valor ou `nil` |
| `DEL <key> [key ...]` | `DEL user:1 user:2` | numero removido |
| `EXPIRE <key> <seconds>` | `EXPIRE user:1 60` | `OK` ou erro |
| `TTL <key>` | `TTL user:1` | segundos restantes ou `-1` |
| `PERSIST <key>` | `PERSIST user:1` | `OK` ou erro |
| `KEYS <pattern>` | `KEYS user:*` | chaves separadas por espaco |
| `EXISTS <key> [key ...]` | `EXISTS user:1 no-key` | quantidade existente |
| `PING [message]` | `PING` / `PING hello` | `PONG` ou `hello` |
| `INFO` | `INFO` | bloco multi-linha de metricas |
| `QUIT` | `QUIT` | `OK` e fecha a conexao |

## Protocolo

Protocolo texto simples, uma linha por comando:

- comando: `COMANDO arg1 arg2\n`
- resposta de sucesso: `OK\n`
- resposta com valor: `valor\n`
- chave ausente: `nil\n`
- erro: `ERR mensagem\n`
- inteiro: `123\n`

## Requisitos

- Go 1.25.x (projeto definido em `go.mod` como `go 1.25.5`)
- Docker Desktop (opcional, para conteinerizacao)

## Instalacao

```bash
git clone <URL_DO_REPOSITORIO>
cd redis-like
go mod download
```

## Build (padrao Go)

Build do servidor:

```bash
go build ./cmd/server
```

Build do cliente:

```bash
go build ./cmd/client
```

Isso gera os executaveis no diretorio atual (`server`/`client`, ou `server.exe`/`client.exe` no Windows).

Se quiser organizar saida em pasta, use `-o` (ex.: `-o bin/server`).

## Execucao

### Servidor (sem AOF)

```bash
go run ./cmd/server --port 6379
```

### Servidor (com AOF)

```bash
go run ./cmd/server --port 6379 --aof --aof-file data.aof
```

Ou, apos build:

```bash
./server --port 6379 --aof --aof-file data.aof
```

## Cliente CLI

O cliente e interativo e recebe `host:port` como argumento.

Executar:

```bash
go run ./cmd/client localhost:6379
```

Ou, apos build:

```bash
./client localhost:6379
```

Depois digitar comandos no terminal:

```text
PING
SET user:1 Alice
GET user:1
QUIT
```

## Testes

Rodar tudo:

```bash
go test ./... -v
```

Rodar apenas servidor:

```bash
go test ./cmd/server -v
```

Rodar apenas storage:

```bash
go test ./internal/storage -v
```

## Teste manual via netcat

```bash
# terminal 1
go run ./cmd/server --port 6379

# terminal 2
echo "PING" | nc localhost 6379
echo "SET mykey myvalue" | nc localhost 6379
echo "GET mykey" | nc localhost 6379
```

## Persistencia AOF

Quando habilitado com `--aof`, comandos de escrita sao appendados no arquivo.
No startup, o servidor executa replay desse arquivo para reconstruir estado.

Comandos persistidos: `SET`, `DEL`, `EXPIRE`, `PERSIST`.

Exemplo de arquivo AOF:

```text
SET user:1 Alice
EXPIRE user:1 60
DEL old:key
```

## Docker

### docker compose

O projeto usa `docker-compose.yml` com:

- build apontando para `Dockerfile`
- bind mount `./data:/app/data`
- servidor rodando com `--aof --aof-file /app/data/data.aof`

Subir:

```bash
docker compose up --build -d
```

Parar:

```bash
docker compose down
```

### docker build direto

```bash
docker build -f Dockerfile -t redis-like-go:latest .
```

## Estrutura de diretorios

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
├── dockerfile
├── go.mod
└── go.sum
```

## Thread safety e concorrencia

- `Storage` protege `map` com `sync.RWMutex`.
- Leitura usa `RLock`, escrita usa `Lock`.
- Cada conexao TCP roda em goroutine separada.
- Cleanup de expiracao roda em goroutine dedicada.
- `Stats` usa atomics para contadores.

## Limitacoes atuais

- Nao implementa protocolo RESP binario (texto puro por linha).
- Nao implementa tipos avancados (listas, sets, hashes).
- Nao implementa clustering, pub/sub, ACL, transacoes.
- Comportamentos seguem a implementacao atual, nao 100% o Redis oficial.

## Regenerar Wire

Se alterar `internal/container/wire.go`:

```bash
go generate ./internal/container
```

ou

```bash
go run github.com/google/wire/cmd/wire ./internal/container
```

## Licença
Projeto educacional!
