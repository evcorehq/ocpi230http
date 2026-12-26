//go:build !unit && !integration

package ocpi230http_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	locationExample   = "location_example"
	energyMixField    = "energy_mix"
	openingTimesField = "opening_times"
	exceptionalHours  = "location_hours_opening_hours_with_exceptional_"
	pageItems         = 100
)

func TestExamples_Locations(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		locationExample,
		"location_example_parking_garage_opening_hours",
		"location_example_uc2_destination_charger",
		"location_example_uc3_destination_charger_not_published",
		"location_example_uc4_limited_visibility",
		"location_example_uc5_home_charge_point",
	} {
		checkExample[types.Location](t, name)
	}
}

// TestExamples_LocationParts reads each example that holds only one field of a
// Location. It puts the field in a whole Location first.
func TestExamples_LocationParts(t *testing.T) {
	t.Parallel()

	for name, field := range map[string]string{
		"location_energymix_example_complete":        energyMixField,
		"location_energymix_example_energy_provider": energyMixField,
		"location_energymix_example_simple":          energyMixField,
		"location_hours_247_open_exception_closing":  "",
		exceptionalHours + "closing":                 "",
		exceptionalHours + "opening":                 "",
		"location_regularhours_example":              openingTimesField,
	} {
		part := readExample(t, name)

		if field == "" {
			// The example is the value of the field.
			field = openingTimesField
		} else {
			part = fieldsOfJSON(t, part)[field]
		}

		location := fieldsOfJSON(t, readExample(t, locationExample))
		location[field] = part

		data, err := json.Marshal(location)
		if err != nil {
			t.Fatal(err)
		}

		checkObject[types.Location](t, name, data)
	}
}

// TestExamples_InvalidEVSE reads the example of a PUT request. It breaks the
// rules of the spec: its Connector leaves out three required fields, and
// physical_reference is a number.
func TestExamples_InvalidEVSE(t *testing.T) {
	t.Parallel()

	_, err := ocpi230http.Decode[types.EVSE](
		readExample(t, "location_put_example_add_evse"),
	)

	faults := types.ValidationErrors(err)

	want := []string{
		"connectors[0].power_type", "connectors[0].max_voltage",
		"connectors[0].max_amperage", "connectors[0].last_updated",
		"physical_reference",
	}

	if !slices.EqualFunc(
		faults, want, func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want %q", err, want)
	}
}

// BenchmarkLocation reads and writes the example of a Location.
func BenchmarkLocation(b *testing.B) {
	data := readExample(b, locationExample)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()

	for b.Loop() {
		location, err := ocpi230http.Decode[types.Location](data)
		if err != nil {
			b.Fatal(err)
		}

		_, err = ocpi230http.Encode(location.Value)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkLocationPage reads a page of 100 Locations.
func BenchmarkLocationPage(b *testing.B) {
	page, err := json.Marshal(
		slices.Repeat(
			[]json.RawMessage{readExample(b, locationExample)}, pageItems,
		),
	)
	if err != nil {
		b.Fatal(err)
	}

	b.SetBytes(int64(len(page)))
	b.ReportAllocs()

	for b.Loop() {
		items, err := ocpi230http.DecodeList[types.Location](page)
		if err != nil || len(items) != pageItems {
			b.Fatal(len(items), err)
		}
	}
}

// fieldsOfJSON returns the fields of data, a JSON object.
func fieldsOfJSON(t *testing.T, data []byte) map[string]json.RawMessage {
	t.Helper()

	var fields map[string]json.RawMessage

	err := json.Unmarshal(data, &fields)
	if err != nil {
		t.Fatal(err)
	}

	return fields
}
