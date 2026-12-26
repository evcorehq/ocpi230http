//go:build !functional && !integration

package ocpi230http

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	types "github.com/evcorehq/ocpi230types"
)

const (
	sampleSection = "Test"
	nameField     = "name"
	flagsField    = "flags"
	innerFlags    = "inner.flags"
	firstCount    = 1
	secondCount   = -2
)

// sample is a class with a field of each cardinality and each JSON type.
type sample struct {
	name   types.CiString3
	price  *types.Number
	counts []int
	flags  []bool
	inner  *sample
}

// newSample refuses an empty list of flags, as the constructor of a class does
// for the cardinality "+".
func newSample(fields sample) (sample, error) {
	if len(fields.flags) == noItems {
		return fields, refused(
			flagsField, "boolean", "", "at least one", sampleSection,
		)
	}

	return fields, nil
}

// readSample reads a sample.
func readSample(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (sample, bool) {
	obj, ok := dec.openObject(path, raw, "Sample", sampleSection)
	if !ok {
		var none sample

		return none, false
	}

	return build(obj, sample{
		name: required(
			obj, nameField,
			textOf("CiString(3)", sampleSection, types.NewCiString3),
		),
		price:  optional(obj, "price", readNumber),
		counts: optionalList(obj, "counts", readInt),
		flags:  requiredList(obj, flagsField, readBool),
		inner:  optional(obj, "inner", readSample),
	}, newSample)
}

// decodeSample reads text as a sample.
func decodeSample(text string) (sample, *decoder) {
	dec := &decoder{errs: nil, unknown: nil}
	value, _ := readSample(dec, "", json.RawMessage(text))

	return value, dec
}

func TestDecoder_ReadsEachField(t *testing.T) {
	t.Parallel()

	got, dec := decodeSample(`{
		"name": "abc", "price": 0.10, "counts": [1, -2], "flags": [true, false],
		"inner": {"name": "d", "flags": [true]}
	}`)

	err := dec.err()
	if err != nil {
		t.Fatal(err)
	}

	if got.name.Value() != "abc" || got.price.String() != "0.1" ||
		!slices.Equal(got.counts, []int{firstCount, secondCount}) ||
		!slices.Equal(got.flags, []bool{true, false}) ||
		got.inner.name.Value() != "d" {
		t.Errorf("got %v", got)
	}
}

// TestDecoder_EmptyFields covers the table "Cardinality" of the chapter
// Terminology.
func TestDecoder_EmptyFields(t *testing.T) {
	t.Parallel()

	const valid = `{"name":"a","flags":[true]`

	for text, want := range map[string][]string{
		valid + `}`:                                 nil,
		valid + `,"price":null,"counts":null}`:      nil,
		valid + `,"counts":[]}`:                     nil,
		`{"name":null,"flags":null}`:                {nameField, flagsField},
		`{}`:                                        {nameField, flagsField},
		`{"name":"a","flags":[]}`:                   {flagsField},
		valid + `,"inner":{"name":"b"}}`:            {innerFlags},
		valid + `,"inner":{"name":"b","flags":[]}}`: {innerFlags},
	} {
		_, dec := decodeSample(text)

		err := dec.err()
		if !slices.Equal(fieldsIn(err), want) ||
			(want != nil && !errors.Is(err, types.ErrEmptyValue)) {
			t.Errorf("%s: got %v, want %v", text, err, want)
		}
	}
}

// fieldsIn returns the field of each fault in err.
func fieldsIn(err error) []string {
	var fields []string //nolint:prealloc // nil means no fault.
	for _, fault := range types.ValidationErrors(err) {
		fields = append(fields, fault.Field)
	}

	return fields
}

func TestDecoder_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	got, dec := decodeSample(`{
		"name": 5, "price": "1", "counts": [1, 1.5, "2", null],
		"flags": [0, null],
		"inner": {"name": "abcd", "counts": {}, "flags": true, "inner": []}
	}`)

	want := []string{
		nameField, "price", "counts[1]", "counts[2]", "counts[3]", "flags[0]",
		"flags[1]", "inner.name", "inner.counts", innerFlags, "inner.inner",
	}

	err := dec.err()
	if !slices.Equal(fieldsIn(err), want) ||
		!errors.Is(err, types.ErrInvalidValue) || got.inner != nil {
		t.Errorf("got %v, %v", got, err)
	}
}

// TestDecoder_KeepsUnknownFields also covers a name that differs only in case.
func TestDecoder_KeepsUnknownFields(t *testing.T) {
	t.Parallel()

	_, dec := decodeSample(`{
		"name": "a", "flags": [true], "PRICE": "x", "added": {"a": [1]},
		"inner": {"name": "b", "flags": [true], "nothing": null}
	}`)

	want := []UnknownField{
		{Path: "inner.nothing", Value: json.RawMessage(`null`)},
		{Path: "PRICE", Value: json.RawMessage(`"x"`)},
		{Path: "added", Value: json.RawMessage(`{"a": [1]}`)},
	}

	same := slices.EqualFunc(dec.unknown, want, func(a, b UnknownField) bool {
		return a.Path == b.Path && string(a.Value) == string(b.Value)
	})

	err := dec.err()
	if err != nil || !same {
		t.Errorf("got %v, %v", dec.unknown, err)
	}
}
