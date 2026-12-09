package pgerr_test

import (
	"errors"
	"fmt"

	"github.com/goloop/pgerr"
)

// serverError stands in for the server error a PostgreSQL driver returns.
type serverError struct {
	Code           string
	ConstraintName string
}

func (e *serverError) Error() string    { return "server error " + e.Code }
func (e *serverError) SQLState() string { return e.Code }

var ErrEmailTaken = errors.New("email is taken")

func createUser() error {
	// A driver would return this from an INSERT.
	return &serverError{Code: "23505", ConstraintName: "users_email_key"}
}

func Example() {
	err := fmt.Errorf("create user: %w", createUser())

	switch {
	case pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key":
		err = ErrEmailTaken
	case pgerr.IsForeignKeyViolation(err):
		err = errors.New("unknown team")
	}
	fmt.Println(err)
	// Output: email is taken
}

func ExampleCode() {
	err := fmt.Errorf("transfer: %w", &serverError{Code: "40001"})

	fmt.Println(pgerr.Code(err), pgerr.Class(err))
	fmt.Println(pgerr.IsTransactionConflict(err))
	fmt.Println(pgerr.Code(errors.New("not from the server")) == "")
	// Output:
	// 40001 40
	// true
	// true
}

func ExampleIs() {
	// A code raised by RAISE EXCEPTION in a PL/pgSQL function.
	err := &serverError{Code: "P0001"}

	fmt.Println(pgerr.Is(err, "P0001"))
	// Output: true
}
