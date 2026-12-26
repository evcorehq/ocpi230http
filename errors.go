package ocpi230http

import (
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
