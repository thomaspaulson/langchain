# Simple Decoupled CRUD Application (Go)

This project demonstrates a **decoupled CRUD app** in Go with clear layers:

- **HTTP Handler** (`internal/user/handler.go`) for transport concerns
- **Service** (`internal/user/service.go`) for business logic/validation
- **Repository interface + in-memory implementation** (`internal/user/repository.go`) for data access
- **Domain model** (`internal/user/model.go`)

## Run

```bash
go run ./cmd/server
```

Server starts on `http://localhost:8080`.

## API

### Create user
```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'
```

### List users
```bash
curl http://localhost:8080/users
```

### Get user
```bash
curl http://localhost:8080/users/1
```

### Update user
```bash
curl -X PUT http://localhost:8080/users/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice Updated","email":"alice.updated@example.com"}'
```

### Delete user
```bash
curl -X DELETE http://localhost:8080/users/1
```

## Test

```bash
go test ./...
```
