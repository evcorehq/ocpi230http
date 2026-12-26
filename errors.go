package ocpi230http

import (
	"errors"
	"strings"

	types "github.com/evcorehq/ocpi230types"
)

// refused returns the error for a value of field that breaks rule. It wraps
// [types.ErrEmptyValue] if value is empty.
func refused(field, typeName, value, rule, section string) error {
	sentinel := types.ErrInvalidValue
	if value == "" {
		sentinel = types.ErrEmptyValue
	}

	return &types.ValidationError{
		Field:   field,
		Type:    typeName,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     sentinel,
	}
}

// mask returns a text of the same length as secret that does not show it. An
// error about a secret holds the mask, so that its text still gives the right
// length.
func mask(secret string) string {
	return strings.Repeat("*", len(secret))
}

// inField returns err with the path field in front of the path of each
// [*types.ValidationError], or nil if err is nil. It copies the errors, so err
// does not change.
func inField(field string, err error) error {
	found := types.ValidationErrors(err)
	errs := make([]error, len(found))

	for i, inner := range found {
		moved := *inner
		moved.Field = strings.TrimSuffix(field+"."+inner.Field, ".")
		errs[i] = &moved
	}

	return errors.Join(errs...)
}
