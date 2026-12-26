//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	endpointsField = "endpoints"
	first          = 0
	oneItem        = 1
	moduleStart    = `{"identifier":"credentials","role":"SENDER",`
	moduleOne      = moduleStart + `"url":"https://example.com/credentials"}`
	details        = `{"version":"2.3.0","endpoints":[` + moduleOne + `]}`
)

func TestVersionDetails_ReadsWhatEncodeWrites(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.Decode[ocpi230http.VersionDetails](
		json.RawMessage("\n" + details),
	)
	if err != nil || got.Unknown != nil {
		t.Fatal(got.Unknown, err)
	}

	endpoint := got.Value.Endpoints[first]
	if got.Value.Version != ocpi230http.VersionNumber230 ||
		endpoint.Identifier != ocpi230http.ModuleIDCredentials ||
		endpoint.Role != ocpi230http.InterfaceRoleSender ||
		endpoint.Url.Value() != "https://example.com/credentials" {
		t.Errorf("got %v", got.Value)
	}

	text, err := ocpi230http.Encode(got.Value)
	if err != nil || string(text) != details {
		t.Errorf(gotWant, text, err, details)
	}
}

func TestVersionDetails_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	for text, want := range map[string][]string{
		emptyList:                            {""},
		jsonNull:                             {""},
		`{}`:                                 {versionField, endpointsField},
		`{"version":"2.3.0","endpoints":[]}`: {endpointsField},
		`{"version":"","endpoints":[5,{"identifier":"a","role":"x"}]}`: {
			versionField, "endpoints[0]", "endpoints[1].role",
			"endpoints[1].url",
		},
	} {
		got, err := ocpi230http.Decode[ocpi230http.VersionDetails](
			json.RawMessage(text),
		)
		if fields := fieldsOf(err); !slices.Equal(fields, want) ||
			got.Value.Version != "" {
			t.Errorf("%s: got %v, want %q", text, err, want)
		}
	}
}

func TestVersionDetails_KeepsUnknownFields(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.Decode[ocpi230http.VersionDetails](json.RawMessage(
		`{"version":"2.3.0","endpoints":[` + moduleOne + `,` +
			moduleStart + `"url":"https://a.b","x":{"y":1}}]}`,
	))
	if err != nil || len(got.Unknown) != oneItem {
		t.Fatal(got.Unknown, err)
	}

	field := got.Unknown[first]
	if field.Path != "endpoints[1].x" || string(field.Value) != `{"y":1}` {
		t.Errorf("got %v", field)
	}
}

// TestVersionDetails_RefusesUnsetFields covers an object without endpoints.
func TestVersionDetails_RefusesUnsetFields(t *testing.T) {
	t.Parallel()

	text, err := ocpi230http.Encode(ocpi230http.VersionDetails{
		Version: ocpi230http.VersionNumber230, Endpoints: nil,
	})
	if text != nil || !slices.Equal(fieldsOf(err), []string{endpointsField}) {
		t.Errorf("got %s, %v", text, err)
	}
}

// FuzzDecode checks that Encode writes every object that Decode accepts.
func FuzzDecode(f *testing.F) {
	f.Add([]byte(details))
	f.Add([]byte(`{"version":"\u00e9","endpoints":[{"role":null}],"x":1}`))
	f.Add([]byte(unclosed))

	f.Add([]byte(`{"id":"1","standard":"CHADEMO","format":"CABLE",` +
		`"power_type":"DC","max_voltage":400,"max_amperage":50,` +
		`"tariff_ids":["a"],"last_updated":"2026-01-01T00:00:00Z"}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		checkEncodes[ocpi230http.VersionDetails](t, data)
		checkEncodes[types.Connector](t, data)
		checkEncodes[types.Location](t, data)
	})
}

// checkEncodes checks that Encode accepts what Decode reads from data.
func checkEncodes[T ocpi230http.Object](t *testing.T, data []byte) {
	t.Helper()

	got, err := ocpi230http.Decode[T](data)
	if err != nil {
		return
	}

	_, err = ocpi230http.Encode(got.Value)
	if err != nil {
		t.Error(err)
	}
}
