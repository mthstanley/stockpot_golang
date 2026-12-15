package core

import "fmt"

type EntityNotFound struct {
	Type  string
	Ident string
	Err   error
}

func (e *EntityNotFound) Error() string {
	return fmt.Sprintf("%s entity with identifier %s not found", e.Type, e.Ident)
}

func (e *EntityNotFound) Unwrap() error {
	return e.Err
}

// InvalidEntity reports an entity that breaks one of its own rules, such as a
// required field left empty.
type InvalidEntity struct {
	Type   string
	Field  string
	Reason string
}

func (e *InvalidEntity) Error() string {
	return fmt.Sprintf("invalid %s: %s %s", e.Type, e.Field, e.Reason)
}

// EntityConflict reports an entity that can't be saved because another one
// already holds a value that must be unique.
type EntityConflict struct {
	Type  string
	Field string
	Value string
	Err   error
}

func (e *EntityConflict) Error() string {
	return fmt.Sprintf("%s with %s %q already exists", e.Type, e.Field, e.Value)
}

func (e *EntityConflict) Unwrap() error {
	return e.Err
}
