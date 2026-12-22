# Database

Mechanus uses [GORM](https://gorm.io) as its ORM. The default backend is SQLite, but PostgreSQL and MySQL are also supported via configuration.

Choosing and setting up a backend is in the [database guide](../configuration/database.md).

## Schema

Migrations are applied automatically on startup via GORM's `AutoMigrate`. All tables use a UUID primary key generated before insert.

### Base model

All entities embed `Model`:

| Column       | Type                 | Description                 |
| ------------ | -------------------- | --------------------------- |
| `id`         | string (UUID)        | Primary key, auto-generated |
| `created_at` | timestamp            |                             |
| `updated_at` | timestamp            |                             |
| `deleted_at` | timestamp (nullable) | Soft-delete                 |
