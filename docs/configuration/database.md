# Database

- [Database](#database)
  - [SQLite (default)](#sqlite-default)
  - [In-memory SQLite](#in-memory-sqlite)
  - [PostgreSQL](#postgresql)
  - [MySQL](#mysql)

Mechanus supports four database backends, configured via CLI flags, environment variables, or the [config file](./config-file.md).

The [settings reference](https://daanv2.github.io/mechanus/reference/settings/) lists every `database.*` setting with its flag, environment variable and default, including the connection pool limits.

The database schema is migrated automatically on every start.

## SQLite (default)

The default backend, built into the binary (pure Go, no cgo or system library needed). If `dsn` is empty or the default `db.sqlite`, the file `db.sqlite` is placed in the [state folder](./config-file.md#other-folders). The Docker image runs from `/app`, so mounting a volume at `/app/.local` keeps the database, see [Run the Docker image](../getting-started/docker.md#what-lives-where).

Any other `dsn` is used as the file path; a relative path is resolved against the working directory.

```yaml
database:
  type: sqlite
  dsn: /path/to/mechanus.db # omit to use the state folder
```

Or with environment variables:

```bash
DATABASE_TYPE=sqlite
DATABASE_DSN=/path/to/mechanus.db
```

## In-memory SQLite

Intended for testing only — all data is lost on shutdown. `dsn` is ignored, and the pool is fixed to a single connection (every new connection to an in-memory SQLite database would be a separate, empty database), overriding the pool settings.

```yaml
database:
  type: memory
```

```bash
DATABASE_TYPE=memory
```

## PostgreSQL

Uses the [pgx](https://github.com/jackc/pgx) driver. The DSN is either key/value pairs or a URL, see [pgconn.ParseConfig](https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn#ParseConfig) for every parameter. Create the database first; Mechanus creates the tables.

```yaml
database:
  type: postgres
  dsn: "host=localhost user=mechanus password=secret dbname=mechanus port=5432 sslmode=disable"
  max-idle-conns: 5
  max-open-conns: 20
  conn-max-lifetime: 30m
```

```bash
DATABASE_TYPE=postgres
DATABASE_DSN="postgres://mechanus:secret@localhost:5432/mechanus?sslmode=disable"
```

## MySQL

Uses the [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql#dsn-data-source-name) DSN format. Keep `parseTime=True`, or timestamps can't be read. Create the database first; Mechanus creates the tables.

```yaml
database:
  type: mysql
  dsn: "mechanus:secret@tcp(localhost:3306)/mechanus?charset=utf8mb4&parseTime=True&loc=Local"
  max-idle-conns: 5
  max-open-conns: 20
  conn-max-lifetime: 30m
```

```bash
DATABASE_TYPE=mysql
DATABASE_DSN="mechanus:secret@tcp(localhost:3306)/mechanus?charset=utf8mb4&parseTime=True&loc=Local"
```

Which data is kept in the database, and which in files, is listed in [what is stored where](./config-file.md#what-is-stored-where).
