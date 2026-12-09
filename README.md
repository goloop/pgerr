[![deps.dev](https://img.shields.io/badge/deps.dev-insights-4c8dbc)](https://deps.dev/go/github.com%2Fgoloop%2Fpgerr) [![Go Reference](https://pkg.go.dev/badge/github.com/goloop/pgerr.svg)](https://pkg.go.dev/github.com/goloop/pgerr) [![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat)](https://github.com/goloop/pgerr/blob/v1/LICENSE) [![Stay with Ukraine](https://img.shields.io/static/v1?label=Stay%20with&message=Ukraine%20♥&color=ffD700&labelColor=0057B8&style=flat)](https://u24.gov.ua/)

# pgerr

`pgerr` classifies PostgreSQL errors by their SQLSTATE code, so a service can
answer 409 for a duplicate or 422 for a refused value instead of turning a
constraint the schema declares on purpose into a 500.

It does not import a database driver. Any error that reports its code through
a `SQLState() string` method takes part, however deeply it is wrapped. The
package has **zero dependencies**.

## Features

- **Driver-neutral** - finds the server error with `errors.As` through `%w`
  wrapping and `errors.Join`, without importing a driver.
- **Named predicates** - unique, foreign key, check, not null and exclusion
  violations, serialization failures, deadlocks, canceled statements and
  unavailable locks.
- **Constraint names** - `Constraint` reads the constraint name from the same
  error the code came from, for tables with several unique keys.
- **Any code** - `Code`, `Class` and `Is` cover the codes without a named
  predicate, such as `P0001` raised by a PL/pgSQL function.
- **Strict** - a malformed code reads as no code; no text matching on messages.

## Installation

```shell
go get github.com/goloop/pgerr
```

Requires Go 1.24 or newer.

## Quick start

```go
_, err := q.CreateUser(ctx, email, name)
switch {
case err == nil:
	// created
case pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key":
	return ErrEmailTaken // 409
case pgerr.IsCheckViolation(err):
	return ErrInvalid // 422
case err != nil:
	return err // 500
}
```

## Predicates

| Function | SQLSTATE |
|---|---|
| `IsUniqueViolation` | `23505` |
| `IsForeignKeyViolation` | `23503` |
| `IsCheckViolation` | `23514` |
| `IsNotNullViolation` | `23502` |
| `IsExclusionViolation` | `23P01` |
| `IsIntegrityViolation` | class `23` |
| `IsSerializationFailure` | `40001` |
| `IsDeadlock` | `40P01` |
| `IsTransactionConflict` | `40001` or `40P01` |
| `IsQueryCanceled` | `57014` |
| `IsLockNotAvailable` | `55P03` |

## Scope

`pgerr` only reads codes. Mapping them to HTTP statuses, retrying a
transaction and handling `sql.ErrNoRows` stay with the service: only the
caller knows whether a transaction and its side effects may run again.

## Documentation

- English reference: [DOC.md](DOC.md)
- Ukrainian reference: [DOC.UK.md](DOC.UK.md)

## License

MIT - see [LICENSE](LICENSE).

## Release v1.0.0

First release.
