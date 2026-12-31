package request

import (
	"encoding/json"
	"errors"

	"github.com/evcorehq/ocpi230http"
)

// Fields is the body of a PATCH request, as [ocpi230http.Patch] gives it.
type Fields interface {
	// Field returns the JSON value of a field, or nil if it is missing or null.
	Field(name string) json.RawMessage
}

// RawFields holds the fields of a body that [ocpi230http.NewPatch] refuses.
type RawFields map[string]json.RawMessage

// RefusedFields returns the fields of a body that [ocpi230http.NewPatch]
// refused only for its last_updated, so that the other faults come back too.
// The bodyErr is the error of NewPatch. It returns none for any other body.
func RefusedFields(body json.RawMessage, bodyErr error) RawFields {
	if bodyErr == nil || errors.Is(bodyErr, ocpi230http.ErrInvalidJSON) {
		return nil
	}

	var fields RawFields

	if json.Unmarshal(body, &fields) != nil {
		return nil
	}

	return fields
}

// Field returns the JSON value of a field, or nil if it is missing or null.
func (f RawFields) Field(name string) json.RawMessage {
	if string(f[name]) == null {
		return nil
	}

	return f[name]
}

// MatchField returns an error if the field has a value that is not the same as
// inURL. So a PATCH cannot rename an object. A field without a value is not
// checked.
//
// It returns the errors of create with the name of the field as their field. It
// also returns a [*types.ValidationError] that wraps [types.ErrInvalidValue] if
// the value is not a JSON string, or if it is another one.
func MatchField[T Text[T]](
	section string,
	field Field,
	inURL T,
	create func(value string) (T, error),
) error {
	if field.Value == nil || string(field.Value) == null {
		return nil
	}

	inBody, err := readText(section, field, create)
	if err != nil {
		return err
	}

	return Match(field.Name, field.Type, section, inURL, inBody)
}
