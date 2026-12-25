# Redis (mini)

A small in-memory key-value store written in Go, with its own TCP client. Built to learn how Redis, TCP and wire protocols work.

It uses a **RESP-inspired** protocol in which `\r\n` is sent as literal text and each request ends with a newline. Use the included client; `redis-cli` and other Redis libraries are not supported.

## Commands

Command names are case-sensitive.

| Command | Description |
|---|---|
| `Ping [message]` | Replies with `Pong` |
| `Set key value` | Stores a value |
| `Get key` | Returns a value |
| `Del key [key ...]` | Deletes keys |
| `Expire key seconds` | Sets a time limit on a key |
| `TTL key` | Returns the seconds left |

## Run

Requires Go 1.24.5 or later.

```bash
git clone https://github.com/zeeshangolang/Redis.git
cd Redis

# server, listens on :8000
go run ./server/cmd

# client, in another terminal
cd client
go run .
```

## Request format

`Get name` is sent as this text, followed by a newline:

```
*2\r\n$3\r\nGet\r\n$4\r\nname\r\n
```

## Limitations

- Data is kept in memory only and is lost on restart.
- Each connection handles one command.
- Values cannot contain spaces if the input is split on whitespace.

## Planned

- Real RESP support
- Persistence (AOF)
- Tests and race detection