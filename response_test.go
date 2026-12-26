//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	// errorResponse is the example "Response with an error" of the spec.
	errorResponse = `{"status_code":2001,` +
		`"status_message":"Missing required field: type",` +
		`"timestamp":"2015-06-30T21:59:59Z"}`
	codeAndTime = `"status_code":1950,"timestamp":"2015-06-30T21:59:59Z"`
	codeField   = "status_code"
	timeField   = "timestamp"
	unclosed    = "{"
	end         = "}"
	gotWant     = "got %s, %v, want %s"
)

func TestParseResponse_ReadsAnError(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParseResponse([]byte(" " + errorResponse + "\n"))
	if err != nil {
		t.Fatal(err)
	}

	if got.StatusCode != ocpi230http.StatusCodeInvalidParameters ||
		got.StatusMessage.Value() != "Missing required field: type" ||
		got.Timestamp.String() != "2015-06-30T21:59:59Z" ||
		got.Data != nil || got.Unknown != nil {
		t.Errorf("got %v", got)
	}

	body, err := got.JSON()
	if err != nil || string(body) != errorResponse {
		t.Errorf(gotWant, body, err, errorResponse)
	}
}

// TestParseResponse_AcceptsAnyData also covers a custom status code.
func TestParseResponse_AcceptsAnyData(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`{}`, `[]`, `""`, `0`, `false`, `[{"a": 1}]`,
	} {
		text := `{"data":` + data + `,` + codeAndTime + end

		got, err := ocpi230http.ParseResponse([]byte(text))
		if err != nil || string(got.Data) != data {
			t.Errorf("%s: got %s, %v", text, got.Data, err)
		}

		body, err := got.JSON()
		if err != nil || string(body) != text {
			t.Errorf(gotWant, body, err, text)
		}
	}
}

func TestParseResponse_NoData(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		`{` + codeAndTime + end,
		`{"data":null,"status_message":null,` + codeAndTime + end,
	} {
		got, err := ocpi230http.ParseResponse([]byte(text))
		if err != nil || got.Data != nil || got.StatusMessage != nil {
			t.Errorf("%s: got %v, %v", text, got, err)
		}
	}
}

func TestParseResponse_KeepsUnknownFields(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParseResponse(
		[]byte(`{"data":{"x":1},"trace":"abc",` + codeAndTime + end),
	)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(got.Unknown))
	for i, field := range got.Unknown {
		names[i] = field.Path + "=" + string(field.Value)
	}

	if want := []string{`trace="abc"`}; !slices.Equal(names, want) {
		t.Errorf("got %q, want %q", names, want)
	}
}

func TestParseResponse_RefusesInvalidJSON(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"", " ", unclosed, "<html>", errorResponse + "x",
		"{\"data\":\"\xff\"}",
	} {
		_, err := ocpi230http.ParseResponse([]byte(text))
		if !errors.Is(err, ocpi230http.ErrInvalidJSON) ||
			types.ValidationErrors(err) != nil {
			t.Errorf("%q: got %v", text, err)
		}
	}
}

func TestParseResponse_RefusesWrongFields(t *testing.T) {
	t.Parallel()

	both := []string{codeField, timeField}

	for text, want := range map[string][]string{
		`[]`:                                     {""},
		`null`:                                   {""},
		`{}`:                                     both,
		`{"status_code":999,"timestamp":"2015"}`: both,
		`{"status_code":"1000","timestamp":1}`:   both,
		`{"STATUS_CODE":1000,"timestamp":null}`:  both,
		`{"status_message":5,` + codeAndTime + end: {"status_message"},
		`{"status_code":1000,"timestamp":` +
			`"0001-01-01T00:00:00Z"}`: {timeField},
	} {
		_, err := ocpi230http.ParseResponse([]byte(text))
		if got := fieldsOf(err); !slices.Equal(got, want) ||
			errors.Is(err, ocpi230http.ErrInvalidJSON) {
			t.Errorf("%s: got %v, want %v", text, err, want)
		}
	}
}

func TestResponse_JSONRefusesWrongFields(t *testing.T) {
	t.Parallel()

	var response ocpi230http.Response

	body, err := response.JSON()
	if body != nil || !slices.Equal(
		fieldsOf(err), []string{codeField, timeField},
	) {
		t.Errorf("got %s, %v", body, err)
	}

	for _, data := range []string{"", unclosed, "\"\xff\""} {
		response.Data = json.RawMessage(data)

		_, err = response.JSON()
		if !errors.Is(err, ocpi230http.ErrInvalidJSON) ||
			!strings.HasPrefix(err.Error(), "data: ") {
			t.Errorf("%q: got %v", data, err)
		}
	}
}

// FuzzParseResponse checks that a parsed response gives the same text after it
// is written and parsed again.
func FuzzParseResponse(f *testing.F) {
	f.Add([]byte(errorResponse))
	f.Add([]byte(`{"data":[1],"x":null,` + codeAndTime + end))
	f.Add([]byte(unclosed))

	f.Fuzz(func(t *testing.T, body []byte) {
		first, err := ocpi230http.ParseResponse(body)
		if err != nil {
			return
		}

		checkRoundTrip(t, first)
	})
}

// checkRoundTrip checks that response can be written, parsed and written again.
func checkRoundTrip(t *testing.T, response ocpi230http.Response) {
	t.Helper()

	written, err := response.JSON()
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := ocpi230http.ParseResponse(written)
	if err != nil {
		t.Fatal(err)
	}

	again, err := parsed.JSON()
	if err != nil || string(again) != string(written) {
		t.Errorf(gotWant, again, err, written)
	}
}
