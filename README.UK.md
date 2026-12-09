[![deps.dev](https://img.shields.io/badge/deps.dev-insights-4c8dbc)](https://deps.dev/go/github.com%2Fgoloop%2Fpgerr) [![Go Reference](https://pkg.go.dev/badge/github.com/goloop/pgerr.svg)](https://pkg.go.dev/github.com/goloop/pgerr) [![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat)](https://github.com/goloop/pgerr/blob/v1/LICENSE) [![Stay with Ukraine](https://img.shields.io/static/v1?label=Stay%20with&message=Ukraine%20♥&color=ffD700&labelColor=0057B8&style=flat)](https://u24.gov.ua/)

# pgerr

`pgerr` класифікує помилки PostgreSQL за кодом SQLSTATE, щоб сервіс відповідав
409 на дублікат чи 422 на відхилене значення, а не перетворював свідомо
оголошене в схемі обмеження на 500.

Пакет не імпортує драйвер бази даних. Бере участь будь-яка помилка, що
повідомляє свій код методом `SQLState() string`, хоч як глибоко її обгорнуто.
**Нуль залежностей**.

## Можливості

- **Незалежність від драйвера** - знаходить помилку сервера через `errors.As`
  крізь обгортки `%w` і `errors.Join`, не імпортуючи драйвер.
- **Іменовані предикати** - порушення unique, foreign key, check, not null і
  exclusion, збої серіалізації, deadlock, скасовані запити й недоступні блокування.
- **Імена обмежень** - `Constraint` читає ім'я обмеження з тієї самої помилки,
  що й код, для таблиць із кількома унікальними ключами.
- **Будь-який код** - `Code`, `Class` та `Is` покривають коди без окремого
  предиката, як-от `P0001` із функції PL/pgSQL.
- **Строгість** - некоректний код вважається відсутнім; жодного пошуку в тексті
  повідомлень.

## Встановлення

```shell
go get github.com/goloop/pgerr
```

Потрібен Go 1.24 або новіший.

## Швидкий старт

```go
_, err := q.CreateUser(ctx, email, name)
switch {
case err == nil:
	// створено
case pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key":
	return ErrEmailTaken // 409
case pgerr.IsCheckViolation(err):
	return ErrInvalid // 422
case err != nil:
	return err // 500
}
```

## Предикати

| Функція | SQLSTATE |
|---|---|
| `IsUniqueViolation` | `23505` |
| `IsForeignKeyViolation` | `23503` |
| `IsCheckViolation` | `23514` |
| `IsNotNullViolation` | `23502` |
| `IsExclusionViolation` | `23P01` |
| `IsIntegrityViolation` | клас `23` |
| `IsSerializationFailure` | `40001` |
| `IsDeadlock` | `40P01` |
| `IsTransactionConflict` | `40001` або `40P01` |
| `IsQueryCanceled` | `57014` |
| `IsLockNotAvailable` | `55P03` |

## Межі

`pgerr` лише читає коди. Відповідність HTTP-статусам, повтор транзакції й
обробка `sql.ErrNoRows` лишаються за сервісом: тільки викликач знає, чи можна
запустити транзакцію та її побічні дії ще раз.

## Документація

- Довідник англійською: [DOC.md](DOC.md)
- Довідник українською: [DOC.UK.md](DOC.UK.md)

## Ліцензія

MIT - див. [LICENSE](LICENSE).

## Реліз v1.0.0

Перший реліз.
