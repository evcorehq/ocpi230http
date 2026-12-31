//go:build !functional && !integration

package request

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	types "github.com/evcorehq/ocpi230types"
)

const (
	readSection = "Transport and format, PATCH"
	readName    = "id"
	readType    = "CiString(36)"
	readValue   = "LOC1"
)

// checkFault checks that err holds one error, for field, that wraps sentinel.
func checkFault(t *testing.T, err, sentinel error, field string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{field},
		func(fault *types.ValidationError, name string) bool {
			return fault.Field == name && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, field)
	}
}

func TestReadText_NamesTheField(t *testing.T) {
	t.Parallel()

	field := Field{Name: readName, Type: readType, Value: []byte(`"LOC1"`)}

	got, err := readText(readSection, field, types.NewCiString36)
	if err != nil || got.Value() != readValue {
		t.Errorf("got %s, %v", got, err)
	}

	for value, want := range map[string]error{
		"null":    types.ErrEmptyValue,
		"1":       types.ErrInvalidValue,
		`"é"`:     types.ErrInvalidValue,
		`["LOC"]`: types.ErrInvalidValue,
	} {
		field.Value = []byte(value)
		_, err = readText(readSection, field, types.NewCiString36)
		checkFault(t, err, want, field.Name)
	}

	field.Value = nil
	_, err = readText(readSection, field, types.NewCiString36)
	checkFault(t, err, types.ErrEmptyValue, field.Name)
}

// FuzzReadText checks that readText refuses a value with a kind that it
// documents, and that it reads an accepted value again as the same value.
func FuzzReadText(f *testing.F) {
	for _, seed := range []string{
		"", null, `""`, `"LOC1"`, `"é"`, "1", `["LOC"]`, `"`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, value []byte) {
		got, err := readId(value)
		if err != nil {
			checkNoText(t, got, err)

			return
		}

		requireSameText(t, got)
	})
}

// requireSameText encodes an accepted value and reads it again.
func requireSameText(t *testing.T, accepted types.CiString36) {
	t.Helper()

	text, err := json.Marshal(accepted.Value())
	if err != nil {
		t.Fatal(err)
	}

	again, err := readId(text)
	if err != nil || again != accepted {
		t.Errorf("read again: %q, %v, want %q", again, err, accepted)
	}
}

// readId reads the JSON value of an identifier with readText.
func readId(value []byte) (types.CiString36, error) {
	return readText(
		readSection, Field{Name: readName, Type: readType, Value: value},
		types.NewCiString36,
	)
}

// checkNoText checks that there is no value, and that err has a kind that
// readText documents.
func checkNoText(t *testing.T, got types.CiString36, err error) {
	t.Helper()

	known := errors.Is(err, types.ErrEmptyValue) ||
		errors.Is(err, types.ErrInvalidValue)
	if !known || got != (types.CiString36{}) {
		t.Errorf("got %q, %v, want no value", got, err)
	}
}
