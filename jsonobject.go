package ocpi230http

import (
	"encoding/json"
	"maps"
	"slices"
)

const (
	objectStart = '{'
	arrayStart  = '['
	noItems     = 0
)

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

// noRule is the constructor of a class that has no rule between its fields.
//
//nolint:ireturn // T is a concrete class.
func noRule[T any](fields T) (T, error) { return fields, nil }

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

// requiredList returns the field name of obj, with the cardinality "+". It
// records a fault if the list is missing or empty.
func requiredList[T any](obj *object, name string, read valueReader[T]) []T {
	raw := obj.take(name)
	if raw == nil {
		obj.missing(name)

		return nil
	}

	path, faults := joinPath(obj.path, name), len(obj.dec.errs)

	values := readList(obj.dec, path, raw, read)
	if len(values) == noItems && len(obj.dec.errs) == faults {
		obj.dec.refuse(
			path, "list", nil, "the list must have at least one item",
			obj.section,
		)
	}

	return values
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
