//go:build !unit && !integration

package ocpi230http_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	exampleFolder     = "testdata/spec/examples"
	locationExample   = "location_example"
	openingTimesField = "opening_times"
	pageItems         = 100
	notFound          = -1
)

// exampleCheck checks the examples of the spec whose name starts with prefix.
type exampleCheck struct {
	prefix string
	check  func(t *testing.T, name string)
}

// exampleChecks returns the check of each example. The first prefix that fits
// counts.
func exampleChecks() []exampleCheck {
	return []exampleCheck{
		// The Tariff has no tax_included.
		{"cdr_example", refusesExample[types.CDR]("tariffs[0].tax_included")},
		{"credentials_", checkExample[ocpi230http.Credentials]},
		{"location_energymix_", checkLocationField("energy_mix")},
		{"location_example", checkExample[types.Location]},
		{"location_hours_", checkOpeningTimes},
		{"location_patch_example_status", refusesPatch[types.EVSE]},
		{"location_patch_example_remove_evse", refusesPatch[types.EVSE]},
		{"location_patch_example_tariff", refusesPatch[types.Connector]},
		{"location_patch_", refusesPatch[types.Location]},
		{"location_put_", refusesExample[types.EVSE](
			"connectors[0].power_type", "connectors[0].max_voltage",
			"connectors[0].max_amperage", "connectors[0].last_updated",
			"physical_reference",
		)},
		{"location_regularhours_", checkLocationField(openingTimesField)},
		{"session_patch_", refusesPatch[types.Session]},
		{"session_", checkExample[types.Session]},
		{"tariff_put_", refusesExample[types.Tariff]("last_updated")},
		{"tariff", checkExample[types.Tariff]},
		{"token_patch_", refusesPatch[types.Token]},
		{"token_", checkExample[types.Token]},
		{"transport_and_format_", checkResponse},
		{"type_displaytext_", checkDisplayText},
		{"version_details_", checkExample[ocpi230http.VersionDetails]},
		{"versions_info_", checkVersions},
	}
}

// TestExamples checks every example of the spec.
func TestExamples(t *testing.T) {
	t.Parallel()

	files, err := os.ReadDir(exampleFolder)
	if err != nil {
		t.Fatal(err)
	}

	checks := exampleChecks()

	for _, file := range files {
		name := strings.TrimSuffix(file.Name(), ".json")

		index := slices.IndexFunc(checks, func(each exampleCheck) bool {
			return strings.HasPrefix(name, each.prefix)
		})
		if index == notFound {
			t.Fatalf("no test reads %s", name)
		}

		checks[index].check(t, name)
	}
}

// refusesExample returns a check for an example that breaks the rules of its
// own chapter. It expects a fault for each of fields.
func refusesExample[T ocpi230http.Object](
	fields ...string,
) func(t *testing.T, name string) {
	return func(t *testing.T, name string) {
		t.Helper()

		_, err := ocpi230http.Decode[T](readExample(t, name))

		if !slices.EqualFunc(
			types.ValidationErrors(err), fields,
			func(fault *types.ValidationError, field string) bool {
				return fault.Field == field
			},
		) {
			t.Errorf("%s: got %v, want %q", name, err, fields)
		}
	}
}

// refusesPatch checks that Decode refuses the body of a PATCH request, which
// leaves out required fields.
func refusesPatch[T ocpi230http.Object](t *testing.T, name string) {
	t.Helper()

	_, err := ocpi230http.Decode[T](readExample(t, name))
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("%s: got %v, want %v", name, err, types.ErrEmptyValue)
	}
}

// checkLocationField returns a check for an example that holds only the field
// of a Location.
func checkLocationField(field string) func(t *testing.T, name string) {
	return func(t *testing.T, name string) {
		t.Helper()
		checkInLocation(
			t, name, field, fieldsOfJSON(t, readExample(t, name))[field],
		)
	}
}

// checkOpeningTimes checks an example that is the value of opening_times.
func checkOpeningTimes(t *testing.T, name string) {
	t.Helper()
	checkInLocation(t, name, openingTimesField, readExample(t, name))
}

// checkInLocation gives the field of a Location the value, and checks the
// Location.
func checkInLocation(
	t *testing.T, name, field string, value json.RawMessage,
) {
	t.Helper()

	location := fieldsOfJSON(t, readExample(t, locationExample))
	location[field] = value

	data, err := json.Marshal(location)
	if err != nil {
		t.Fatal(err)
	}

	checkObject[types.Location](t, name, data)
}

// checkDisplayText checks a DisplayText inside a CommandResponse.
func checkDisplayText(t *testing.T, name string) {
	t.Helper()
	checkObject[types.CommandResponse](t, name, slices.Concat(
		[]byte(`{"result":"REJECTED","timeout":0,"message":[`),
		readExample(t, name), []byte("]}"),
	))
}

// checkVersions checks an example that is a list of versions.
func checkVersions(t *testing.T, name string) {
	t.Helper()

	data := readExample(t, name)

	items, err := ocpi230http.DecodeList[ocpi230http.Version](data)
	if err != nil {
		t.Fatal(err)
	}

	versions := make([]ocpi230http.Version, len(items))
	for index, item := range items {
		if item.Err != nil || item.Unknown != nil {
			t.Errorf("item %d: %v, %v", index, item.Err, item.Unknown)
		}

		versions[index] = item.Value
	}

	text, err := ocpi230http.EncodeList(versions)
	checkSameJSON(t, text, err, data)
}

// checkResponse checks an example of a response.
func checkResponse(t *testing.T, name string) {
	t.Helper()

	body := readExample(t, name)

	response, err := ocpi230http.ParseResponse(body)
	if err != nil || response.Unknown != nil {
		t.Fatal(name, response.Unknown, err)
	}

	text, err := response.JSON()
	checkSameJSON(t, text, err, body)
}

// BenchmarkResponse reads a response with version details, and writes it.
func BenchmarkResponse(b *testing.B) {
	body := readExample(b, "transport_and_format_version_details_example")
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()

	for b.Loop() {
		response, err := ocpi230http.ParseResponse(body)
		if err != nil {
			b.Fatal(err)
		}

		details, err := ocpi230http.Decode[ocpi230http.VersionDetails](
			response.Data,
		)
		if err != nil {
			b.Fatal(err)
		}

		response.Data, err = ocpi230http.Encode(details.Value)
		if err != nil {
			b.Fatal(err)
		}

		_, err = response.JSON()
		if err != nil {
			b.Fatal(err)
		}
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

// readExample returns the text of an example of the spec.
func readExample(tb testing.TB, name string) json.RawMessage {
	tb.Helper()

	text, err := fs.ReadFile(
		os.DirFS(exampleFolder), name+".json",
	)
	if err != nil {
		tb.Fatal(err)
	}

	return text
}

// checkExample reads the example name as a T, and checks that Encode gives the
// same JSON values.
func checkExample[T ocpi230http.Object](t *testing.T, name string) {
	t.Helper()
	checkObject[T](t, name, readExample(t, name))
}

// checkObject reads data as a T, and checks that Encode gives the same JSON
// values. A fault message starts with name.
func checkObject[T ocpi230http.Object](t *testing.T, name string, data []byte) {
	t.Helper()

	got, err := ocpi230http.Decode[T](data)
	if err != nil || got.Unknown != nil {
		t.Fatal(name, got.Unknown, err)
	}

	text, err := ocpi230http.Encode(got.Value)
	checkSameJSON(t, text, err, data)
}

// checkSameJSON checks that err is nil, and that got and want hold the same
// JSON values.
func checkSameJSON(t *testing.T, got []byte, err error, want []byte) {
	t.Helper()

	var gotValue, wantValue any

	gotErr := json.Unmarshal(got, &gotValue)
	wantErr := json.Unmarshal(want, &wantValue)

	if err != nil || gotErr != nil || wantErr != nil ||
		!reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("got %s, %v, want %s", got, err, want)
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
