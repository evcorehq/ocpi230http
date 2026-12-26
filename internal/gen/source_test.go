//go:build !functional && !integration

package gen

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	cableType = "Cable"
	plugType  = "Plug"
)

// fakeTypes is a source with one class for each shape of field.
const fakeTypes = `package ocpi230types

// Cable is a class.
//
// Spec: OCPI 2.3.0 Edition 2, Locations,
// Cable class.
type Cable struct{}

// CableFields holds the fields.
type CableFields struct {
	// MaxPower is max_power, number, required: "a list that can be empty".
	MaxPower Number
	// IsNew is is_new, boolean, optional.
	IsNew *bool
	// Plugs is plugs, items of type [Plug], a list with at least one item:
	// "can be empty".
	Plugs []Plug
	// Ids is ids, a list of CiString(36) that can be empty: "The IDs."
	Ids []CiString36
}

// NewCable creates a Cable.
func NewCable(fields CableFields) (Cable, error) { return Cable{}, nil }

// Plug is an enum.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Plug enum.
type Plug string

// ParsePlug reads a Plug.
func ParsePlug(input string) (Plug, error) { return "", nil }

// CiString36 is a text.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString36 struct{}
`

// findCable returns the types of the class Cable. The source is text and a test
// file, which must be ignored.
func findCable(text string) (map[string]typeInfo, error) {
	return find(fstest.MapFS{
		"types.go":      fakeFile(text),
		"types_test.go": fakeFile("not Go"),
	}, []string{cableType})
}

// fakeFile returns a file with text.
func fakeFile(text string) *fstest.MapFile {
	var file fstest.MapFile

	file.Data = []byte(text)

	return &file
}

func TestFind(t *testing.T) {
	t.Parallel()

	got, err := findCable(fakeTypes)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]typeInfo{}

	for _, info := range []typeInfo{
		{
			name: cableType, kind: kindClass, specName: cableType,
			section: "Locations, Cable class", constructor: "NewCable",
			fields: []field{
				{"MaxPower", "max_power", "Number", "Required"},
				{"IsNew", "is_new", "bool", "Optional"},
				{"Plugs", "plugs", plugType, "RequiredList"},
				{"Ids", "ids", "CiString36", "OptionalList"},
			},
		},
		{"Number", kindBuiltIn, "", "", "", nil},
		{"bool", kindBuiltIn, "", "", "", nil},
		{
			plugType, kindText, plugType, "Locations, Plug enum", "ParsePlug",
			nil,
		},
		{
			"CiString36", kindText, "CiString(36)", "Types, CiString",
			"NewCiString36", nil,
		},
	} {
		want[info.name] = info
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// TestFind_RefusesUnclearSource changes one text of the source, so that the
// generator would have to guess.
func TestFind_RefusesUnclearSource(t *testing.T) {
	t.Parallel()

	for before, after := range map[string]string{
		"MaxPower is max_power,":         "MaxPower is maxpower,",
		"a list with at least one item:": "a list:",
		"Plugs []Plug":                   "Plugs [][]Plug",
		"[]Plug":                         "[]Socket",
		"Types, CiString.":               "Types",
		"CableFields struct {":           "CableFields int; type C struct {",
	} {
		found, err := findCable(
			strings.ReplaceAll(fakeTypes, before, after),
		)
		if !errors.Is(err, errSource) {
			t.Errorf("%q: got %v, %v", after, found, err)
		}
	}
}

func TestFind_RefusesInvalidGo(t *testing.T) {
	t.Parallel()

	_, err := findCable("package")
	if err == nil {
		t.Error("got no error")
	}
}

func TestSpecName(t *testing.T) {
	t.Parallel()

	names := []string{"String", "String10", "CiString", "CiString4", "EVSE"}
	want := []string{"string", "string(10)", "CiString", "CiString(4)", "EVSE"}

	for index, name := range names {
		names[index] = specName(name)
	}

	if !slices.Equal(names, want) {
		t.Errorf("got %q, want %q", names, want)
	}
}
