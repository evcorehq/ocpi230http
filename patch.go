package ocpi230http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	types "github.com/evcorehq/ocpi230types"
)

const (
	lastUpdatedName = "last_updated"
	periodsName     = "charging_periods"
	// bracket is the length of the "[" or the "]" of a JSON array.
	bracket      = 1
	patchSection = "Transport and format, PATCH"
	// lastUpdatedSection is the same in each module that has a PATCH.
	lastUpdatedSection = "Receiver Interface, PATCH Method"
)

// Patchable lists the classes that a [Patch] can change.
type Patchable interface {
	types.Location | types.EVSE | types.Connector | types.Session |
		types.Token
}

// Patch is the body of a PATCH request: the fields of an object T that change.
//
// It holds the fields as JSON. The rules between the fields of T are about the
// whole object, so [Patch.Apply] checks them on the result.
//
// A field that is null is the same as a field that is missing: it does not
// change. The spec treats both alike (Terminology, Cardinality), and says that
// PATCH "is not suitable to remove information shared earlier".
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, PATCH.
type Patch[T Patchable] struct {
	fields      map[string]json.RawMessage
	lastUpdated types.DateTime
	body        json.RawMessage
}

// NewPatch reads body, the JSON object with the fields that change.
//
// It returns an error that wraps [ErrInvalidJSON] if body is not
// valid JSON or is empty. Otherwise it returns a [*types.ValidationError] that
// wraps:
//   - [types.ErrEmptyValue] if last_updated is missing, null or empty: "Any
//     request to the PATCH method SHALL contain the last_updated field."
//   - [types.ErrInvalidValue] if last_updated is not a DateTime, or if body is
//     not a JSON object.
//
// It does not check the other fields. [Patch.Apply] does.
func NewPatch[T Patchable](body json.RawMessage) (Patch[T], error) {
	fields, err := readFields(body)
	if err != nil {
		return Patch[T]{}, err
	}

	dec := &decoder{errs: nil, unknown: nil}
	obj := &object{
		dec: dec, path: "", section: lastUpdatedSection,
		fields: maps.Clone(fields), faults: noItems,
	}

	lastUpdated := required(
		obj, lastUpdatedName,
		textOf(dateTimeType, dateTimeSection, types.NewDateTime),
	)

	err = dec.err()
	if err != nil {
		return Patch[T]{}, err
	}

	return Patch[T]{
		fields: fields, lastUpdated: lastUpdated, body: slices.Clone(body),
	}, nil
}

// Body returns the JSON of the patch, exactly as [NewPatch] got it.
func (p Patch[T]) Body() json.RawMessage { return slices.Clone(p.body) }

// LastUpdated returns the field last_updated. The Receiver also sets it on the
// parents of the object.
func (p Patch[T]) LastUpdated() types.DateTime { return p.lastUpdated }

// Field returns the JSON value of the field name at the top of the patch, or
// nil if the field is missing or null, so if it does not change.
func (p Patch[T]) Field(name string) json.RawMessage {
	value := p.fields[name]
	if string(value) == jsonNull {
		return nil
	}

	return slices.Clone(value)
}

// Nulls returns the names of the fields at the top of the patch that are null,
// in the order of the names. They do not change the object. A platform that
// sends them may expect that they remove information.
func (p Patch[T]) Nulls() []string {
	var names []string

	for _, name := range slices.Sorted(maps.Keys(p.fields)) {
		if string(p.fields[name]) == jsonNull {
			names = append(names, name)
		}
	}

	return names
}

// Apply returns a copy of stored with the changes of the patch. It does not
// change stored. The Unknown of the result holds the fields of the patch that
// the spec does not name, without the space in their JSON.
//
// A field of the patch replaces the whole field of the object, also when it is
// a list or an object. The spec defines no way to change a part of one.
//
// The charging_periods of a Session are the exception: "this SHALL be processed
// as a request to add all the ChargingPeriod objects to the existing Session
// object". An empty list changes nothing. So do not apply the same patch twice:
// the second time adds the same periods again.
//
// It returns the errors of [Encode] for stored, and those of
// [Decode] for the result.
func (p Patch[T]) Apply(stored T) (Decoded[T], error) {
	encoded, err := Encode(stored)
	if err != nil {
		return Decoded[T]{}, fmt.Errorf(
			"the stored object: %w", err,
		)
	}

	fields, err := readFields(encoded)
	if err != nil {
		return Decoded[T]{}, err
	}

	periods := fields[periodsName]

	for name, value := range p.fields {
		if string(value) != jsonNull {
			fields[name] = value
		}
	}

	if isSession[T]() {
		fields[periodsName] = joinLists(periods, p.Field(periodsName))
	}

	merged, err := writeFields(fields)
	if err != nil {
		return Decoded[T]{}, err
	}

	return Decode[T](merged)
}

// isSession reports whether T is a Session.
func isSession[T Patchable]() bool {
	var object T

	_, found := any(object).(types.Session)

	return found
}

// joinLists returns the JSON array with the values of stored and then those of
// added. Each one can be nil, for no values. If added is not an array, it
// returns added, and the check of the whole object refuses it.
func joinLists(stored, added json.RawMessage) json.RawMessage {
	var first, second []json.RawMessage

	if added == nil {
		return stored
	}

	switch {
	case json.Unmarshal(added, &second) != nil:
		return added
	case len(second) == noValues:
		return stored
	case json.Unmarshal(stored, &first) != nil, len(first) == noValues:
		return added
	default:
		// Without the "]" of stored and the "[" of added.
		return slices.Concat(
			stored[:len(stored)-bracket], []byte(","), added[bracket:],
		)
	}
}

// readFields returns the fields of the JSON object in body.
func readFields(body json.RawMessage) (map[string]json.RawMessage, error) {
	raw, err := parseJSON(body)
	if err != nil {
		return nil, err
	}

	dec := &decoder{errs: nil, unknown: nil}

	obj, ok := dec.openObject("", raw, "PATCH body", patchSection)
	if !ok {
		return nil, dec.err()
	}

	return obj.fields, nil
}

// writeFields returns the JSON object with fields. It does not escape "<", ">"
// and "&", which json.Marshal does.
func writeFields(fields map[string]json.RawMessage) (json.RawMessage, error) {
	var text bytes.Buffer

	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(fields)
	if err != nil {
		return nil, fmt.Errorf("write the patched object: %w", err)
	}

	return text.Bytes(), nil
}
