// Package pgerr classifies PostgreSQL errors by their SQLSTATE code, so a
// service can answer 409 for a duplicate or 422 for a refused value instead
// of turning a constraint the schema declares on purpose into a 500.
//
// The package does not import a driver. It finds, with errors.As, the first
// error in the chain that has the method
//
//	SQLState() string
//
// which is how a PostgreSQL driver reports the code the server sent. Any
// error type with that method takes part, wrapped with %w or joined with
// errors.Join, and no type needs to know about this package.
//
// # Classifying
//
//	switch {
//	case pgerr.IsUniqueViolation(err):
//		return ErrAlreadyExists
//	case pgerr.IsForeignKeyViolation(err):
//		return ErrUnknownParent
//	case pgerr.IsTransactionConflict(err):
//		return ErrTryAgain
//	}
//
// Code returns the raw five-character SQLSTATE, Class its two-character
// class, and Is compares against any code, including ones without a named
// predicate here.
//
// # Constraint names
//
// When one table has several unique keys, the code alone does not say which
// one failed. Constraint reads the constraint name from the same error the
// code came from:
//
//	if pgerr.IsUniqueViolation(err) && pgerr.Constraint(err) == "users_email_key" {
//		return ErrEmailTaken
//	}
//
// # What it does not do
//
// It does not map errors to HTTP statuses, retry transactions or wrap
// sql.ErrNoRows: those are the service's decisions. A serialization failure
// may succeed when the whole transaction runs again, but only the caller
// knows whether its side effects allow that.
package pgerr
