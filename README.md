# Go Hello API (GO_USERS + logging)

- GORM SQL logging (prints executed SQL)
- App-level logs in handlers

## Table
```
CREATE TABLE `GO_USERS` (
  `SEQ_NBR` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'Unique identifier',
  `PSWD` varchar(128) COLLATE utf8mb4_bin NOT NULL,
  `EMAIL` varchar(50) COLLATE utf8mb4_bin NOT NULL COMMENT 'EMAIL',
  PRIMARY KEY (`SEQ_NBR`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='GO USERS';

```

## Structure
```
cmd/server/main.go
internal/config/config.go
internal/database/database.go
internal/models/user.go
internal/handlers/{basic.go,users.go}
internal/router/router.go
go.mod
.env.example
```

## Configure
Copy `.env.example` to `.env` and set:
```
PORT and MYSQL_DSN
```
> Ensure table **GO_USERS** already exists with columns `SEQ_NBR` (PK, auto-increment), `EMAIL`, `PSWD`.

## Run
```bash
go mod tidy
go run ./cmd/server
```

## Routes
- `GET /hello?test=...` – optional; echoes
- `POST /ping` – body `{ "test": "..." }` required
- `POST /users` – body `{ "email":"a@b.com","password":"123" }` → inserts into `GO_USERS`
- `GET /users?email=...&password=...` – filters by equality on `EMAIL`/`PSWD`; empty -> all

## Logging
- GORM SQL logging is enabled at `Info` level.
- Handlers log key actions, e.g. inserts and query filters.
