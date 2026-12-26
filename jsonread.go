package ocpi230http

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"

	types "github.com/evcorehq/ocpi230types"
)

const (
	jsonNull    = "null"
	objectStart = '{'
	arrayStart  = '['
	textStart   = '"'
	firstByte   = 0
	noItems     = 0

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

// object holds the fields of one JSON object that no reader has taken yet.
type object struct {
	dec *decoder
	// path is the path to the object, empty at the top.
	path string
	// section is the place in the spec that lists the fields.
	section string
	fields  map[string]json.RawMessage
	// faults is the number of faults before the object.
	faults int
}

// openObject reads raw as a JSON object of the class typeName. It records a
// fault and returns false if raw is another JSON value.
func (d *decoder) openObject(
	path string,
	raw json.RawMessage,
	typeName, section string,
) (*object, bool) {
	var fields map[string]json.RawMessage

	if raw[firstByte] != objectStart || json.Unmarshal(raw, &fields) != nil {
		d.refuse(
			path, typeName, raw, "the value must be a JSON object", section,
		)

		return nil, false
	}

	return &object{
		dec: d, path: path, section: section, fields: fields,
		faults: len(d.errs),
	}, true
}

// take returns the value of the field name and removes the field from the
// object. It returns nil if the field is missing or null: "If not set, it might
// be null, or the field might be omitted" (Terminology, Cardinality).
func (o *object) take(name string) json.RawMessage {
	raw := o.fields[name]
	delete(o.fields, name)

	if string(raw) == jsonNull {
		return nil
	}

	return raw
}

// close records each field that no reader has taken as an unknown field, in the
// order of the names.
func (o *object) close() {
	for _, name := range slices.Sorted(maps.Keys(o.fields)) {
		o.dec.unknown = append(o.dec.unknown, UnknownField{
			Path: joinPath(o.path, name), Value: o.fields[name],
		})
	}
}

// build closes obj and creates its class from fields. It does not call create
// if a field has a fault, because the constructor would report it again.
//
//nolint:ireturn // T is a concrete class.
func build[F, T any](
	obj *object,
	fields F,
	create func(F) (T, error),
) (T, bool) {
	var zero T

	obj.close()

	if len(obj.dec.errs) != obj.faults {
		return zero, false
	}

	value, err := create(fields)
	if err != nil {
		obj.dec.errs = append(obj.dec.errs, inField(obj.path, err))

		return zero, false
	}

	return value, true
}

// required returns the field name of obj, with the cardinality 1.
//
//nolint:ireturn // T is a concrete type.
func required[T any](obj *object, name string, read valueReader[T]) T {
	raw := obj.take(name)
	if raw == nil {
		obj.missing(name)

		var zero T

		return zero
	}

	value, _ := read(obj.dec, joinPath(obj.path, name), raw)

	return value
}

// missing records that the required field name has no value.
func (o *object) missing(name string) {
	o.dec.refuse(
		joinPath(o.path, name), "required field", nil,
		"the field must be present", o.section,
	)
}

// optional returns the field name of obj, with the cardinality "?", or nil if
// it has no value.
func optional[T any](obj *object, name string, read valueReader[T]) *T {
	raw := obj.take(name)
	if raw == nil {
		return nil
	}

	value, ok := read(obj.dec, joinPath(obj.path, name), raw)
	if !ok {
		return nil
	}

	return &value
}

// optionalList returns the field name of obj, with the cardinality "*".
func optionalList[T any](obj *object, name string, read valueReader[T]) []T {
	raw := obj.take(name)
	if raw == nil {
		return nil
	}

	return readList(obj.dec, joinPath(obj.path, name), raw, read)
}

// requiredList returns the field name of obj, with the cardinality "+". The
// constructor of the class refuses an empty list.
func requiredList[T any](obj *object, name string, read valueReader[T]) []T {
	raw := obj.take(name)
	if raw == nil {
		obj.missing(name)

		return nil
	}

	return readList(obj.dec, joinPath(obj.path, name), raw, read)
}

// readList reads each item of raw with read.
func readList[T any](
	dec *decoder,
	path string,
	raw json.RawMessage,
	read valueReader[T],
) []T {
	items, ok := openList(dec, path, raw)
	if !ok {
		return nil
	}

	values := make([]T, len(items))
	for i, item := range items {
		values[i], _ = read(dec, indexPath(path, i), item)
	}

	return values
}

// openList returns the items of raw. It records a fault and returns false if
// raw is not a JSON array.
func openList(
	dec *decoder,
	path string,
	raw json.RawMessage,
) ([]json.RawMessage, bool) {
	var items []json.RawMessage

	if raw[firstByte] != arrayStart || json.Unmarshal(raw, &items) != nil {
		dec.refuse(
			path, "list", raw, "the value must be a JSON array",
			cardinalitySection,
		)

		return nil, false
	}

	return items, true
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
