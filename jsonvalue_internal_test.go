//go:build !functional && !integration

package ocpi230http

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	types "github.com/evcorehq/ocpi230types"
)

// valuePath is the path that the tests of a value give to its reader.
const valuePath = "parent.list[2]"

// jsonTrue is a JSON value that only the reader of a boolean accepts.
const jsonTrue = "true"

const emptyObject = "{}"

// readAll reads each text with read. It returns the values, and the texts that
// read refuses with exactly one fault at valuePath.
func readAll[T any](
	t *testing.T,
	read valueReader[T],
	texts ...string,
) ([]T, []string) {
	t.Helper()

	var (
		values  []T
		refused []string
	)

	for _, text := range texts {
		dec := &decoder{errs: nil, unknown: nil}

		value, ok := read(dec, valuePath, json.RawMessage(text))
		if ok {
			values = append(values, value)

			continue
		}

		err := dec.err()
		if slices.Equal(faultFields(err), []string{valuePath}) &&
			errors.Is(err, types.ErrInvalidValue) {
			refused = append(refused, text)
		}
	}

	return values, refused
}

// faultFields returns the field of each fault in err.
func faultFields(err error) []string {
	var fields []string //nolint:prealloc // nil means no fault.
	for _, fault := range types.ValidationErrors(err) {
		fields = append(fields, fault.Field)
	}

	return fields
}

// checkRead checks that read gives want for good, and refuses each text of bad.
func checkRead[T comparable](
	t *testing.T,
	read valueReader[T],
	good string,
	want T,
	bad ...string,
) {
	t.Helper()

	values, refused := readAll(t, read, append(bad, good)...)
	if !slices.Equal(values, []T{want}) || !slices.Equal(refused, bad) {
		t.Errorf("got %v, refused %q, want %v", values, refused, want)
	}
}

func TestTextOf(t *testing.T) {
	t.Parallel()

	read := textOf("CiString(3)", "Test", func(text string) (string, error) {
		value, err := types.NewCiString3(text)

		return value.Value(), err
	})

	checkRead(
		t, read, `"\u0061b"`, "ab",
		`"abcd"`, `5`, jsonTrue, jsonNull, emptyObject, `["a"]`,
	)
}

// TestReadNumber also covers digits that a float64 would lose.
func TestReadNumber(t *testing.T) {
	t.Parallel()

	const digits = "12345678901234.0001"

	read := func(
		dec *decoder,
		path string,
		raw json.RawMessage,
	) (string, bool) {
		value, ok := readNumber(dec, path, raw)

		return value.String(), ok
	}

	checkRead(
		t, read, digits, digits, `"1"`, jsonTrue, jsonNull, emptyObject, `[1]`,
	)
}

func TestReadInt(t *testing.T) {
	t.Parallel()

	const want = -20

	checkRead(
		t, readInt, `-20`, want,
		`1.5`, `1e2`, `"2"`, jsonNull, emptyObject, `[]`,
		`99999999999999999999`,
	)
}

func TestReadBool(t *testing.T) {
	t.Parallel()

	checkRead(
		t, readBool, jsonTrue, true, `0`, `"true"`, jsonNull, emptyObject, `[]`,
	)
}

func TestPaths(t *testing.T) {
	t.Parallel()

	const (
		index = 2
		path  = "a"
	)

	got := []string{
		joinPath("", path), joinPath(path, ""), joinPath(path, "b"),
		indexPath(path, index),
	}
	if want := []string{path, path, "a.b", "a[2]"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
