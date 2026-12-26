//go:build !unit && !integration

package ocpi230http_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi230http"
)

// TestExamples_Objects reads each example of an object in the spec and writes
// it back.
func TestExamples_Objects(t *testing.T) {
	t.Parallel()

	checkExample[ocpi230http.Credentials](t, "credentials_example")
	checkExample[ocpi230http.Credentials](t, "credentials_example2")
	checkExample[ocpi230http.Credentials](t, "credentials_example3")
	checkExample[ocpi230http.Credentials](t, "credentials_example4")
	checkExample[ocpi230http.VersionDetails](t, "version_details_example")
	checkExample[ocpi230http.VersionDetails](t, "version_details_example2")
}

// TestExamples_Versions reads the example of the version information endpoint
// and writes it back.
func TestExamples_Versions(t *testing.T) {
	t.Parallel()

	data := readExample(t, "versions_info_example")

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

// TestExamples_Responses reads each example of a response and writes it back.
func TestExamples_Responses(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"transport_and_format_get_token_example",
		"transport_and_format_get_token_list_example",
		"transport_and_format_version_details_example",
		"transport_and_format_version_info_example",
	} {
		body := readExample(t, name)

		response, err := ocpi230http.ParseResponse(body)
		if err != nil || response.Unknown != nil {
			t.Fatal(name, response.Unknown, err)
		}

		text, err := response.JSON()
		checkSameJSON(t, text, err, body)
	}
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

// readExample returns the text of an example of the spec.
func readExample(tb testing.TB, name string) json.RawMessage {
	tb.Helper()

	text, err := fs.ReadFile(
		os.DirFS("testdata/spec/examples"), name+".json",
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
