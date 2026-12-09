# pgerr - reference

`pgerr` classifies PostgreSQL errors by SQLSTATE. Full English reference;
Ukrainian in [DOC.UK.md](DOC.UK.md).

## Contents

- [Model](#model)
- [Codes](#codes)
- [Predicates](#predicates)
- [Constraint names](#constraint-names)
- [Wrapped and joined errors](#wrapped-and-joined-errors)
- [Scope](#scope)

## Model

PostgreSQL reports every error with a five-character SQLSTATE code: the first
two characters are the class (`23` integrity constraint violation, `40`
transaction rollback), the last three the condition. A driver exposes the code
on its server error type through the method

```go
SQLState() string
```

`pgerr` looks for that method with `errors.As`. It imports no driver, and no
driver needs to import it: the method is the whole contract.

## Codes

```go
func Code(err error) string
func Class(err error) string
func Is(err error, code string) bool
```

`Code` returns the SQLSTATE of the first error in the chain that has the
method, or `""`. A code is accepted only when it is exactly five characters,
each a digit or an upper-case ASCII letter; anything else reads as `""`, so a
broken carrier never matches a predicate. A typed nil carrier also reads as
`""`. If a custom `SQLState`, `As` or `Unwrap` method panics while the
package reads the code, classification returns `""`.

`Class` returns the first two characters of `Code`, or `""`. `Is` compares
against any code and never matches `""`.

The constants `UniqueViolation`, `ForeignKeyViolation`, `CheckViolation`,
`NotNullViolation`, `ExclusionViolation`, `SerializationFailure`,
`DeadlockDetected`, `QueryCanceled` and `LockNotAvailable` hold the codes the
predicates use.

## Predicates

| Function | Condition |
|---|---|
| `IsUniqueViolation` | `23505` duplicate key |
| `IsForeignKeyViolation` | `23503` missing or still referenced row |
| `IsCheckViolation` | `23514` value refused by a CHECK constraint |
| `IsNotNullViolation` | `23502` NULL in a NOT NULL column |
| `IsExclusionViolation` | `23P01` row refused by an exclusion constraint |
| `IsIntegrityViolation` | any code of class `23` |
| `IsSerializationFailure` | `40001` |
| `IsDeadlock` | `40P01` |
| `IsTransactionConflict` | `40001` or `40P01` |
| `IsQueryCanceled` | `57014` |
| `IsLockNotAvailable` | `55P03`, as with `NOWAIT` or `lock_timeout` |

`IsQueryCanceled` cannot tell a `statement_timeout` from a cancellation the
client asked for: the server sends the same code. Check the context of the
call when that difference matters.

## Constraint names

```go
func Constraint(err error) string
```

When one table has several unique keys, the code does not say which failed.
`Constraint` returns the constraint name from the same error `Code` reads. The
name is the value of an exported `string` field named `ConstraintName`
declared directly on that error's struct type, which is where a server error
carries it. It returns `""` when there is no valid code, no such field, or the
field is empty.

```go
if pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key" {
	return ErrEmailTaken
}
```

Taking both from one error matters: in a chain that holds two server errors,
the code of one and the name of the other would describe a failure that never
happened.

## Wrapped and joined errors

Errors wrapped with `%w` are unwrapped. In an `errors.Join` tree the first
carrier in the order `errors.As` walks decides, for the code and for the
constraint alike. An error formatted with `%v` is plain text and is never
classified; neither is any message that merely contains a code.

## Scope

`pgerr` reads codes and nothing else. It does not map them to HTTP statuses,
retry transactions or handle `sql.ErrNoRows`. A serialization failure may
succeed when the whole transaction runs again, but whether its reads and side
effects allow that is the caller's decision.
