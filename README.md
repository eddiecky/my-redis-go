# my-redis-go

A lightweight, Redis-compatible in-memory key-value server written in Go from scratch. This project implements the Redis Serialization Protocol (RESP) and supports multiple data types, making it fully compatible with standard Redis clients like `redis-cli`.

Inspired by the tutorial series [Building Your Redis From Scratch](https://medium.com/gitconnected/building-your-redis-from-scratch-implementing-a-basic-server-in-go-de74147c79d5).

---

## Features

- **RESP Protocol**: Full implementation of the Redis Serialization Protocol (RESP) for request parsing and response serialization
- **Multiple Data Types**:
  - **Strings**: `SET`, `GET`, `DEL`
  - **Hashes**: `HSET`, `HGET`, `HGETALL`
  - **Lists**: `LPUSH`, `RPUSH`, `LRANGE`, `LPOP`, `RPOP`
  - **Sets**: `SADD`, `SMEMBERS`, `SREM`, `SISMEMBER`
- **TTL Expiration**: `SET` with `EX` (seconds) and `PX` (milliseconds) expiration support
- **Authentication**: Optional `AUTH` password protection
- **Concurrent Connections**: Goroutine-per-connection model for handling multiple clients simultaneously
- **Redis Client Compatible**: Works out of the box with `redis-cli` and any standard Redis client library

---

## Architecture

```
+------------+     +------------+     +------------+     +------------+
|   Client   | --> |  Listener  | --> |  Handler   | --> |   Store    |
| (redis-cli)|     |  (TCP)     |     | (RESP I/O) |     | (In-Mem)   |
+------------+     +------------+     +------------+     +------------+
                                          |
                                          v
                                     +------------+
                                     |   RESP     |
                                     |  Parser/   |
                                     | Serializer |
                                     +------------+
```

### Components

| Package | Purpose |
|---------|---------|
| `resp/` | RESP protocol parser and serializer. Handles bulk strings, arrays, simple strings, errors, integers, and null values. |
| `store/` | In-memory data store with support for strings, hashes, lists, and sets. Includes TTL expiration and concurrent-safe access via `sync.RWMutex`. |
| `handler/` | Command dispatcher. Parses incoming commands and routes them to the appropriate store operation, then serializes the response. |
| `main.go` | TCP listener, connection accept loop, and graceful shutdown handling. |

---

## Getting Started

### Prerequisites

- Go 1.21 or later
- `redis-cli` (optional, for testing)

### Build

```bash
go build -o my-redis-go .
```

### Run

```bash
# Default port (6379), no password
./my-redis-go

# Custom port
./my-redis-go 6380

# With password authentication
./my-redis-go 6379 mypassword
```

### Test with redis-cli

```bash
# Terminal 1: Start the server
./my-redis-go

# Terminal 2: Connect with redis-cli
redis-cli -p 6379

> PING
PONG
> SET name Alice
OK
> GET name
"Alice"
> SET temp "hot" EX 5
OK
> HSET user:1 name Bob age 25
(integer) 2
> HGET user:1 name
"Bob"
> HGETALL user:1
1) "name"
2) "Bob"
3) "age"
4) "25"
> LPUSH mylist a b c
(integer) 3
> LRANGE mylist 0 -1
1) "c"
2) "b"
3) "a"
> LPOP mylist
"c"
> SADD myset x y z
(integer) 3
> SMEMBERS myset
1) "x"
2) "y"
3) "z"
> SISMEMBER myset x
(integer) 1
> DEL name user:1 mylist myset
(integer) 4
> FLUSHDB
OK
```

### Authentication (Optional)

Start the server with a password:

```bash
./my-redis-go 6379 mypassword
```

**With redis-cli:**
```bash
redis-cli -p 6379
> AUTH mypassword
OK
> PING
PONG
```

**With Node.js (`ioredis`):**
```javascript
const Redis = require('ioredis');
const redis = new Redis({
    host: '127.0.0.1',
    port: 6379,
    password: 'mypassword',
});

await redis.ping(); // "PONG"
```

---

## Supported Commands

### Strings
| Command | Description |
|---------|-------------|
| `SET key value [EX seconds] [PX milliseconds]` | Set a string value with optional TTL |
| `GET key` | Get the value of a key |
| `DEL key [key ...]` | Delete one or more keys |

### Hashes
| Command | Description |
|---------|-------------|
| `HSET key field value [field value ...]` | Set hash fields |
| `HGET key field` | Get the value of a hash field |
| `HGETALL key` | Get all fields and values of a hash |

### Lists
| Command | Description |
|---------|-------------|
| `LPUSH key value [value ...]` | Prepend values to a list |
| `RPUSH key value [value ...]` | Append values to a list |
| `LRANGE key start stop` | Get a range of elements from a list |
| `LPOP key` | Remove and return the first element |
| `RPOP key` | Remove and return the last element |

### Sets
| Command | Description |
|---------|-------------|
| `SADD key member [member ...]` | Add members to a set |
| `SMEMBERS key` | Get all members of a set |
| `SREM key member [member ...]` | Remove members from a set |
| `SISMEMBER key member` | Check if a member exists in a set |

### Server
| Command | Description |
|---------|-------------|
| `PING` | Test server connectivity |
| `AUTH password` | Authenticate with password |
| `INFO` | Get server information |
| `FLUSHDB` | Remove all keys |

---

## Project Structure

```
my-redis-go/
├── main.go              # Server entry point
├── go.mod               # Go module definition
├── README.md            # This file
├── resp/
│   └── resp.go          # RESP protocol implementation
├── store/
│   └── store.go         # In-memory data store
└── handler/
    └── handler.go       # Command dispatcher & executor
```

---

## Design Notes

- **Parser**: Uses a stateful `bufio.Reader` approach rather than a fixed-size buffer, ensuring correct handling of partial reads, pipelined commands, and arbitrarily large values.
- **Storage**: Uses a standard `map` protected by `sync.RWMutex` rather than `sync.Map`, providing better type safety and performance for this key-value workload.
- **Expiration**: A background goroutine checks for expired keys every second. Expired keys are also lazily checked on read operations.

---

## Future Enhancements

- [ ] Publish/Subscribe (Pub/Sub)
- [ ] Sorted Sets (ZSET)
- [ ] Transactions (MULTI/EXEC)
- [ ] Persistence (RDB / AOF)
- [ ] Replication (Master/Replica)
- [ ] Lua scripting
- [ ] Eviction policies (LRU/LFU)

---

## License

MIT
