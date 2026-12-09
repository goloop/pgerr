package pgerr

import (
	"errors"
	"reflect"
)

// SQLSTATE codes the predicates of this package recognize. The full list is
// in the "PostgreSQL Error Codes" appendix of the PostgreSQL documentation.
const (
	UniqueViolation      = "23505"
	ForeignKeyViolation  = "23503"
	CheckViolation       = "23514"
	NotNullViolation     = "23502"
	ExclusionViolation   = "23P01"
	SerializationFailure = "40001"
	DeadlockDetected     = "40P01"
	QueryCanceled        = "57014"
	LockNotAvailable     = "55P03"
)

// stater is the method a driver's server error exposes to report its
// SQLSTATE. Any error type with this method takes part, without importing
// this package.
type stater = interface {
	SQLState() string
}

// carrier returns the first error in err's tree that reports a SQLSTATE,
// in the order errors.As walks the tree.
func carrier(err error) stater {
	if err == nil {
		return nil
	}
	if s, ok := err.(stater); ok {
		return s
	}
	return wrappedCarrier(err)
}

func wrappedCarrier(err error) (result stater) {
	// A wrapper can hold a typed nil whose As or Unwrap method panics.
	defer func() {
		if recover() != nil {
			result = nil
		}
	}()
	var s stater
	if errors.As(err, &s) {
		return s
	}
	return nil
}

// Code returns the SQLSTATE of the first error in err's tree that reports
// one, or "" when there is none or the code is not five characters from
// [0-9A-Z]. Unknown but well-formed codes are returned as they are.
func Code(err error) string {
	code := safeState(carrier(err))
	if !valid(code) {
		return ""
	}
	return code
}

// Constraint returns the name of the constraint a violation names, read
// from the same error Code reads: the first in err's tree that reports a
// SQLSTATE. The name is the value of an exported string field named
// ConstraintName declared directly on that error's struct type, the field
// a server error carries the constraint in. It returns "" when Code(err)
// is "", when the error has no such field, or when the field is empty.
//
// Reading the name from the same error as the code matters: a unique
// violation of one index must not be taken for a violation of another.
//
//	if pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key" {
//		return ErrEmailTaken
//	}
func Constraint(err error) string {
	s := carrier(err)
	if !valid(safeState(s)) {
		return ""
	}
	return field(s, "ConstraintName")
}

var stringType = reflect.TypeFor[string]()

// field returns the exported string field name declared directly on the
// struct behind v, or "" when there is none.
func field(v any, name string) string {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ""
	}
	sf, ok := rv.Type().FieldByName(name)
	if !ok || len(sf.Index) != 1 || !sf.IsExported() || sf.Type != stringType {
		return ""
	}
	return rv.Field(sf.Index[0]).String()
}

// Class returns the two-character class of the SQLSTATE of err ("23" for
// every integrity constraint violation), or "" when Code(err) is "".
func Class(err error) string {
	code := Code(err)
	if code == "" {
		return ""
	}
	return code[:2]
}

// Is reports whether err carries exactly the given SQLSTATE.
func Is(err error, code string) bool {
	return code != "" && Code(err) == code
}

// IsUniqueViolation reports a duplicate key (23505).
func IsUniqueViolation(err error) bool { return Code(err) == UniqueViolation }

// IsForeignKeyViolation reports a reference to a row that does not exist,
// or the removal of a row that is still referenced (23503).
func IsForeignKeyViolation(err error) bool { return Code(err) == ForeignKeyViolation }

// IsCheckViolation reports a value a CHECK constraint refuses (23514).
func IsCheckViolation(err error) bool { return Code(err) == CheckViolation }

// IsNotNullViolation reports a NULL in a NOT NULL column (23502).
func IsNotNullViolation(err error) bool { return Code(err) == NotNullViolation }

// IsExclusionViolation reports a row an exclusion constraint refuses, such
// as an overlapping range (23P01).
func IsExclusionViolation(err error) bool { return Code(err) == ExclusionViolation }

// IsIntegrityViolation reports any integrity constraint violation: the
// whole class 23.
func IsIntegrityViolation(err error) bool { return Class(err) == "23" }

// IsSerializationFailure reports a transaction aborted because it could not
// be serialized with concurrent ones (40001).
func IsSerializationFailure(err error) bool { return Code(err) == SerializationFailure }

// IsDeadlock reports a transaction aborted to break a deadlock (40P01).
func IsDeadlock(err error) bool { return Code(err) == DeadlockDetected }

// IsTransactionConflict reports a transaction the server aborted to protect
// concurrent data integrity: a serialization failure or a deadlock. Such a
// transaction may succeed when run again from the start, but deciding to
// rerun it, including any side effects outside the database, is the
// caller's business.
func IsTransactionConflict(err error) bool {
	code := Code(err)
	return code == SerializationFailure || code == DeadlockDetected
}

// IsQueryCanceled reports a statement the server canceled (57014). The
// code alone does not say whether a statement_timeout fired or the client
// asked for the cancellation.
func IsQueryCanceled(err error) bool { return Code(err) == QueryCanceled }

// IsLockNotAvailable reports a lock that could not be taken at once, as
// with NOWAIT or a lock_timeout that expired (55P03).
func IsLockNotAvailable(err error) bool { return Code(err) == LockNotAvailable }

// safeState calls SQLState. A typed nil carrier reports nothing, whether
// or not its method could run on a nil receiver, and so does one whose
// method panics.
func safeState(s stater) (code string) {
	if isNil(s) {
		return ""
	}
	defer func() {
		if recover() != nil {
			code = ""
		}
	}()
	return s.SQLState()
}

// isNil reports whether v holds a nil pointer, map, slice, channel,
// function or interface.
func isNil(v any) bool {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.Interface:
		return rv.IsNil()
	}
	return !rv.IsValid()
}

// valid reports whether code is a well-formed SQLSTATE: exactly five
// characters, each a digit or an upper-case ASCII letter.
func valid(code string) bool {
	if len(code) != 5 {
		return false
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}
