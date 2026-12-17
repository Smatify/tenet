# Changelog

## v0.2.2 (2026-12-17)

- A pointer field (`*string`, `*int64`, …) counts as changed by the value
  it points to: a new pointer to the stored value wrote the row again and
  moved its version, and a value written through the loaded pointer
  (`*note.Title = "x"`) was never written.

## v0.2.1 (2026-12-04)

- A nested preload path (`With("games", "games.players")`) goes on from
  the collections an earlier path loaded: the next level was skipped and
  each of them loaded lazily, one query per entity (40,000 queries for
  the players of the maps of a year of matches).

## v0.2.0 (2026-11-19)

- `unique:` on the entity header declares unique indexes over several fields
  or to-one associations, with the groups, orders and predicates of `index:`
  (`unique:campaign|user`).
- `tenet.Insert[T]` runs on MySQL and MariaDB: bulk inserts, streamed rows,
  `INSERT … SELECT` and upserts (`ON DUPLICATE KEY UPDATE`, with
  `{excluded.Field}` as the proposed row).
- A loaded row whose identifier is the zero value (e.g. a user with ID 0) is
  written as that value when another entity references it; it was written
  as NULL.

## gen v0.1.1 (2026-11-07)

- `go run github.com/smatify/tenet/gen/cmd/tenet@latest` works: the module
  has no replace directive any more.

## v0.1.0 (2026-11-07)

The first release. The API may still change before v1.0.0.

- Entity manager in the style of Doctrine: unit of work, identity map,
  `Persist`/`Remove`/`Flush` in one transaction in dependency order, only
  changed columns written, lifecycle hooks and an event manager, optimistic
  and pessimistic locking, filters and soft delete.
- Mapping with struct tags in two styles: Doctrine (unexported fields,
  generated getters with lazy loading) and Go (exported fields,
  `tenet.Ref[T]`); traits for IDs (int, UUIDv7) and timestamps, embeddables,
  inheritance, generated identity columns, indexes over several fields
  with the order of each column (`index:startsAt desc nulls last|id`).
- Associations (many-to-one, one-to-many, one-to-one, many-to-many) with
  cascades, orphan removal, lazy, extra lazy and eager loading; lazy loads
  batched to avoid N+1; `With` joins to-one associations into the query.
- Queries with typed field references or field names, joins (also on
  conditions, sub queries and lateral), projections read with `Scan`,
  pagination, iteration, DQL and native SQL; `NULLS FIRST/LAST` on every
  database; `In` lists of any length on Postgres; bulk update, insert
  (upserts, streamed from an iterator in batches) and delete.
- Migrations in Go or SQL, generated from the difference between the
  entities and the database, with locking, dry runs and rollback by run.
- Project console (`migrations:*`, `schema:*`, `fixtures:load`) and maker
  (`make:entity`, `make:migration`, `make:fixtures`, …), the `tenet` CLI and
  a vet analyzer.
- Dialects for Postgres, MySQL/MariaDB, SQLite and SQL Server;
  OpenTelemetry tracing in `extra/tenetotel`.
- Go 1.26 or newer.
