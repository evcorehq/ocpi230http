package ocpi230http

import (
	"encoding/json"
	"errors"
	"strconv"

	types "github.com/evcorehq/ocpi230types"
)

const (
	jsonNull  = "null"
	textStart = '"'
	firstByte = 0

	cardinalitySection = "Terminology, Cardinality"
)

// decoder collects what the readers find in one JSON text: the faults, and the
// fields that the spec does not name.
type decoder struct {
	errs    []error
	unknown []UnknownField
}

// valueReader reads raw, the JSON value of the field at path. It records each
// fault in dec, and returns false if there is one.
//
// raw is valid JSON with no space around it, as encoding/json gives it.
type valueReader[T any] func(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (T, bool)

// err returns every fault, joined, or nil.
func (d *decoder) err() error { return errors.Join(d.errs...) }

// refuse records that raw, the value of the field at path, breaks rule.
func (d *decoder) refuse(
	path, typeName string,
	raw json.RawMessage,
	rule, section string,
) {
	d.errs = append(
		d.errs, refused(path, typeName, string(raw), rule, section),
	)
}

// textOf returns the reader of a type that is a JSON string, such as a
// CiString, a DateTime or an enum. create is its constructor.
func textOf[T any](
	typeName, section string,
	create func(string) (T, error),
) valueReader[T] {
	return func(dec *decoder, path string, raw json.RawMessage) (T, bool) {
		var (
			zero T
			text string
		)

		if raw[firstByte] != textStart || json.Unmarshal(raw, &text) != nil {
			dec.refuse(
				path, typeName, raw, "the value must be a JSON string", section,
			)

			return zero, false
		}

		return created(dec, path, text, create)
	}
}

// created returns the value that create makes from text. It records its errors
// as faults of the field at path.
//
//nolint:ireturn // T is a concrete type.
func created[T any](
	dec *decoder,
	path, text string,
	create func(string) (T, error),
) (T, bool) {
	value, err := create(text)
	if err != nil {
		var zero T

		dec.errs = append(dec.errs, inField(path, err))

		return zero, false
	}

	return value, true
}

// readNumber reads a number from its text, so that no digit is lost.
func readNumber(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (types.Number, bool) {
	return created(dec, path, string(raw), types.NewNumber)
}

// readInt reads an int.
func readInt(dec *decoder, path string, raw json.RawMessage) (int, bool) {
	value, err := strconv.Atoi(string(raw))
	if err != nil {
		dec.refuse(
			path, intType, raw, "the value must be a whole JSON number",
			"Types, number",
		)

		return noValues, false
	}

	return value, true
}

// readBool reads a boolean.
//
//nolint:revive // The type valueReader explains the two results.
func readBool(dec *decoder, path string, raw json.RawMessage) (bool, bool) {
	var value bool

	err := json.Unmarshal(raw, &value)
	if err != nil || string(raw) == jsonNull {
		dec.refuse(
			path, "boolean", raw, "the value must be true or false",
			cardinalitySection,
		)

		return false, false
	}

	return value, true
}

// joinPath returns the path of field inside the object at path.
func joinPath(path, field string) string {
	if path == "" || field == "" {
		return path + field
	}

	return path + "." + field
}

// indexPath returns the path of the item index of the list at path.
func indexPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}
