package pgerr

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
)

// serverError stands in for a driver's server error.
type serverError struct {
	code       string
	constraint string
}

func (e *serverError) Error() string    { return "server error " + e.code }
func (e *serverError) SQLState() string { return e.code }

// valueError has the method on a value receiver.
type valueError struct{ code string }

func (e valueError) Error() string    { return "value error" }
func (e valueError) SQLState() string { return e.code }

func TestPredicates(t *testing.T) {
	tests := []struct {
		code string
		pred func(error) bool
	}{
		{"23505", IsUniqueViolation},
		{"23503", IsForeignKeyViolation},
		{"23514", IsCheckViolation},
		{"23502", IsNotNullViolation},
		{"23P01", IsExclusionViolation},
		{"40001", IsSerializationFailure},
		{"40P01", IsDeadlock},
		{"57014", IsQueryCanceled},
		{"55P03", IsLockNotAvailable},
	}
	for _, tt := range tests {
		err := &serverError{code: tt.code}
		if !tt.pred(err) {
			t.Errorf("%s: predicate is false", tt.code)
		}
		if !Is(err, tt.code) {
			t.Errorf("%s: Is is false", tt.code)
		}
		for _, other := range tests {
			if other.code != tt.code && other.pred(err) {
				t.Errorf("%s: predicate for %s is true", tt.code, other.code)
			}
		}
	}
}

func TestGroups(t *testing.T) {
	for _, code := range []string{"23505", "23503", "23514", "23502", "23P01", "23000", "23001"} {
		if !IsIntegrityViolation(&serverError{code: code}) {
			t.Errorf("%s is not an integrity violation", code)
		}
	}
	if IsIntegrityViolation(&serverError{code: "40001"}) {
		t.Error("40001 is an integrity violation")
	}
	for _, code := range []string{"40001", "40P01"} {
		if !IsTransactionConflict(&serverError{code: code}) {
			t.Errorf("%s is not a transaction conflict", code)
		}
	}
	for _, code := range []string{"40000", "40002", "40003", "57014"} {
		if IsTransactionConflict(&serverError{code: code}) {
			t.Errorf("%s is a transaction conflict", code)
		}
	}
}

func TestCodeAndClass(t *testing.T) {
	tests := []struct {
		err   error
		code  string
		class string
	}{
		{nil, "", ""},
		{errors.New("duplicate key 23505"), "", ""},
		{sql.ErrNoRows, "", ""},
		{context.Canceled, "", ""},
		{context.DeadlineExceeded, "", ""},
		{&serverError{code: "23505"}, "23505", "23"},
		{&serverError{code: "XX000"}, "XX000", "XX"},
		{&serverError{code: "P0001"}, "P0001", "P0"},
		{valueError{code: "22001"}, "22001", "22"},
		{&serverError{code: ""}, "", ""},
		{&serverError{code: "2350"}, "", ""},
		{&serverError{code: "235050"}, "", ""},
		{&serverError{code: "23p01"}, "", ""},
		{&serverError{code: "23 05"}, "", ""},
		{&serverError{code: "2350é"}, "", ""},
	}
	for _, tt := range tests {
		if got := Code(tt.err); got != tt.code {
			t.Errorf("Code(%v) = %q, want %q", tt.err, got, tt.code)
		}
		if got := Class(tt.err); got != tt.class {
			t.Errorf("Class(%v) = %q, want %q", tt.err, got, tt.class)
		}
	}
	if Is(errors.New("x"), "") || Is(&serverError{code: ""}, "") {
		t.Error("Is matched the empty code")
	}
}

func TestWrapping(t *testing.T) {
	base := &serverError{code: "23505"}
	wrapped := fmt.Errorf("insert user: %w", fmt.Errorf("tx: %w", base))
	if !IsUniqueViolation(wrapped) {
		t.Error("wrapped error not classified")
	}
	if IsUniqueViolation(fmt.Errorf("insert user: %v", base)) {
		t.Error("an error formatted without wrapping must not be classified")
	}

	// errors.Join: the first carrier in tree order decides.
	other := &serverError{code: "40001"}
	if got := Code(errors.Join(base, other)); got != "23505" {
		t.Errorf("Join(base, other) = %q", got)
	}
	if got := Code(errors.Join(other, base)); got != "40001" {
		t.Errorf("Join(other, base) = %q", got)
	}
	if got := Code(errors.Join(errors.New("plain"), other)); got != "40001" {
		t.Errorf("Join(plain, other) = %q", got)
	}
}

func TestTypedNilCarrier(t *testing.T) {
	var nilErr *serverError
	var err error = nilErr
	if got := Code(err); got != "" {
		t.Errorf("Code(typed nil) = %q", got)
	}
	if got := Code(fmt.Errorf("wrap: %w", err)); got != "" {
		t.Errorf("Code(wrapped typed nil) = %q", got)
	}
}

// panicky simulates a typed nil whose method dereferences its receiver.
type panicky struct{ code *string }

func (p *panicky) Error() string    { return "panicky" }
func (p *panicky) SQLState() string { return *p.code }

func TestPanickingCarrier(t *testing.T) {
	for _, err := range []error{(*panicky)(nil), &panicky{}, fmt.Errorf("wrap: %w", (*fs.PathError)(nil))} {
		if Code(err) != "" || Constraint(err) != "" {
			t.Error("unexpected classification for an unreadable error")
		}
	}
}

// stateAlias exposes a carrier through the errors.As hook.
type stateAlias struct{ target *driverError }

func (stateAlias) Error() string { return "wrapped server error" }
func (a stateAlias) As(target any) bool {
	s, ok := target.(*interface{ SQLState() string })
	if ok {
		*s = a.target
	}
	return ok
}

func TestCustomAs(t *testing.T) {
	err := stateAlias{&driverError{Code: UniqueViolation, ConstraintName: "users_key"}}
	if Code(err) != UniqueViolation || Constraint(err) != "users_key" {
		t.Fatal("custom As lost the server error")
	}
}

func BenchmarkCode(b *testing.B) {
	direct := &driverError{Code: UniqueViolation}
	for _, tc := range []struct {
		name string
		err  error
	}{{"Direct", direct}, {"Wrapped", fmt.Errorf("insert: %w", direct)}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Code(tc.err)
			}
		})
	}
}

func FuzzCode(f *testing.F) {
	for _, s := range []string{"23505", "", "23p01", "XX000", "\x00\x00\x00\x00\x00", "40P01"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var want string
		if len(s) == 5 && strings.Trim(s, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ") == "" {
			want = s
		}
		err := fmt.Errorf("w: %w", &serverError{code: s})
		if code := Code(err); code != want || Class(err) != want[:min(2, len(want))] {
			t.Fatalf("Code(%q) = %q, Class = %q", s, code, Class(err))
		}
	})
}

// driverError mirrors how a driver's server error carries the constraint.
type driverError struct {
	Code           string
	ConstraintName string
	TableName      string
}

func (e *driverError) Error() string    { return "driver error" }
func (e *driverError) SQLState() string { return e.Code }

type embedded struct{ ConstraintName string }

type promoted struct {
	embedded
	code string
}

func (e *promoted) Error() string    { return "promoted" }
func (e *promoted) SQLState() string { return e.code }

type wrongType struct{ ConstraintName int }

func (e wrongType) Error() string    { return "wrong type" }
func (e wrongType) SQLState() string { return "23505" }

func TestConstraint(t *testing.T) {
	email := &driverError{Code: "23505", ConstraintName: "users_email_key"}
	login := &driverError{Code: "23505", ConstraintName: "users_login_key"}

	if got := Constraint(fmt.Errorf("create: %w", email)); got != "users_email_key" {
		t.Errorf("Constraint = %q", got)
	}
	// Code and constraint come from the same carrier.
	if got := Constraint(errors.Join(login, email)); got != "users_login_key" {
		t.Errorf("Constraint(Join) = %q", got)
	}
	tests := []error{
		nil,
		errors.New("plain"),
		&serverError{code: "23505", constraint: "unexported"},
		&driverError{Code: "bad", ConstraintName: "users_email_key"},
		&promoted{embedded: embedded{ConstraintName: "x"}, code: "23505"},
		wrongType{ConstraintName: 1},
		(*driverError)(nil),
	}
	for _, err := range tests {
		if got := Constraint(err); got != "" {
			t.Errorf("Constraint(%#v) = %q, want empty", err, got)
		}
	}
	if got := Constraint(valueCarrier{ConstraintName: "v_key"}); got != "v_key" {
		t.Errorf("Constraint(value) = %q", got)
	}
}

type valueCarrier struct{ ConstraintName string }

func (e valueCarrier) Error() string    { return "value carrier" }
func (e valueCarrier) SQLState() string { return "23503" }

// nilSafe answers without touching its receiver, even when nil.
type nilSafe struct{}

func (*nilSafe) Error() string    { return "nil safe" }
func (*nilSafe) SQLState() string { return "23505" }

func TestNilSafeCarrier(t *testing.T) {
	var n *nilSafe
	if got := Code(n); got != "" {
		t.Errorf("Code(typed nil) = %q", got)
	}
	// errors.As stops at the first carrier: the typed nil decides.
	if got := Code(errors.Join(n, &serverError{code: "40001"})); got != "" {
		t.Errorf("Code(Join(nil, real)) = %q", got)
	}
	if got := Code(&nilSafe{}); got != "23505" {
		t.Errorf("Code(non-nil) = %q", got)
	}
}

type named string

type namedField struct{ ConstraintName named }

func (e namedField) Error() string    { return "named" }
func (e namedField) SQLState() string { return "23505" }

func TestConstraintExactString(t *testing.T) {
	if got := Constraint(namedField{ConstraintName: "x"}); got != "" {
		t.Errorf("Constraint(named string type) = %q", got)
	}
}
