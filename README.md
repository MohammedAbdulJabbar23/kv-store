# Go Key-Value Store with Write-Ahead Log

A fault-tolerant key-value store implemented in Go with write-ahead logging for durability and crash recovery.

## Features

- **GET/SET/DEL operations** - Basic key-value operations
- **Write-ahead logging (WAL)** - Ensures durability
- **Crash recovery** - Automatically recovers state from WAL on restart
- **Concurrent access** - Thread-safe operations using RWMutex
- **TCP server** - Simple text-based protocol

## Architecture

### Components

**Store** - In-memory hash map with thread-safe concurrent access  
**WAL (Write-Ahead Log)** - Append-only log with fsync for durability  
**Server** - TCP server handling client connections

### How It Works

1. Client sends command (SET/GET/DEL)
2. For writes (SET/DEL), command is first appended to WAL
3. After WAL append, operation is applied to in-memory store
4. On crash, server replays WAL to reconstruct state

## Installation
```bash
git clone https://github.com/MohammedAbdulJabbar23/kv-store.git
cd kvstore
go build ./cmd/kvstore
```

## Usage

### Start Server
```bash
./kvstore --data ./data
```

### Connect as Client
```bash
telnet localhost 8080

> SET mykey myvalue
OK
> GET mykey
myvalue
> DEL mykey
OK
> GET mykey
NIL
> KEYS
key1 key2 key3
> PING
PONG
```

## Protocol

### Commands

- `SET <key> <value>` - Set a key-value pair
- `GET <key>` - Get value for key (returns NIL if not found)
- `DEL <key>` - Delete a key
- `KEYS` - List all keys
- `PING` - Health check (returns PONG)

## Testing
```bash
go test ./...
```

Current test coverage:
- Store operations (set, get, delete)
- Concurrent access
- Server command handling

## Crash Recovery

The WAL ensures durability. On startup:

1. Server opens WAL file
2. Replays all entries sequentially
3. Reconstructs in-memory state
4. Resumes normal operation

Example:
```go
func (s *Server) Recover() error {
    return s.Wal.Replay(func(line string) {
        s.HandleCommand(line, false) // replay without writing to WAL again
    })
}
```

## Concurrency

The store uses `sync.RWMutex` for thread-safe access:
- Multiple readers can access concurrently
- Writers get exclusive access
- Optimized for read-heavy workloads

## Limitations

Current limitations (planned improvements):

- **Single node only** - No replication
- **No snapshots** - WAL grows unbounded
- **Simple text protocol** - Values cannot contain spaces
- **No persistence for deletes** - Tombstones not compacted
- **No authentication** - Open TCP connection

## Future Work

- [ ] Add Raft consensus for multi-node replication
- [ ] Implement WAL snapshots/compaction
- [ ] Binary protocol with length-prefixed values
- [ ] Benchmarks and performance testing
- [ ] Client libraries (Go, Python)
- [ ] Metrics and monitoring

## License

MIT

## Author

Built to learn distributed systems fundamentals including:
- Durability guarantees
- Crash recovery mechanisms
- Concurrent data structure design
- Network protocol implementation
