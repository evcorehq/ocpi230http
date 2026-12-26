//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	noItems      = 0
	urlField     = "url"
	versionField = "version"
	jsonNull     = "null"
	emptyList    = "[]"
	oneVersion   = `{"version":"2.3.0","url":"https://example.com/2.3.0"}`
)

func TestDecode_ReadsWhatEncodeWrites(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.Decode[ocpi230http.Version](
		json.RawMessage("\n" + oneVersion),
	)
	if err != nil || got.Unknown != nil {
		t.Fatal(got.Unknown, err)
	}

	if got.Value.Version != ocpi230http.VersionNumber230 ||
		got.Value.Url.Value() != "https://example.com/2.3.0" {
		t.Errorf("got %v", got.Value)
	}

	text, err := ocpi230http.Encode(got.Value)
	if err != nil || string(text) != oneVersion {
		t.Errorf(gotWant, text, err, oneVersion)
	}
}

func TestDecode_RefusesWrongFields(t *testing.T) {
	t.Parallel()

	for text, want := range map[string][]string{
		emptyList:                  {""},
		jsonNull:                   {""},
		"{}":                       {versionField, urlField},
		`{"version":"","url":"x"}`: {versionField, urlField},
	} {
		got, err := ocpi230http.Decode[ocpi230http.Version](
			json.RawMessage(text),
		)
		if fields := fieldsOf(err); !slices.Equal(fields, want) ||
			got.Value.Version != "" {
			t.Errorf("%s: got %v, want %q", text, err, want)
		}
	}
}

func TestDecode_RefusesInvalidJSON(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"", unclosed} {
		data := json.RawMessage(text)

		_, err := ocpi230http.Decode[ocpi230http.Version](data)
		_, listErr := ocpi230http.DecodeList[ocpi230http.Version](data)

		if !errors.Is(err, ocpi230http.ErrInvalidJSON) ||
			!errors.Is(listErr, ocpi230http.ErrInvalidJSON) {
			t.Errorf("%q: got %v and %v", text, err, listErr)
		}
	}
}

// TestDecodeList_KeepsTheGoodItems also covers an unknown field, which belongs
// to its own item.
func TestDecodeList_KeepsTheGoodItems(t *testing.T) {
	t.Parallel()

	items, err := ocpi230http.DecodeList[ocpi230http.Version](json.RawMessage(
		`[` + oneVersion + `,{"version":"2.2.1"},7,` +
			`{"version":"3.0","url":"https://a.b","x":1}]`,
	))
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, len(items))
	for index, item := range items {
		got[index] = item.Value.Version.String()
		for _, field := range fieldsOf(item.Err) {
			got[index] += "!" + field
		}

		for _, field := range item.Unknown {
			got[index] += "?" + field.Path
		}
	}

	if want := []string{"2.3.0", "!url", "!", "3.0?x"}; !slices.Equal(
		got, want,
	) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDecodeList_WithoutItems(t *testing.T) {
	t.Parallel()

	for _, data := range []json.RawMessage{
		nil, json.RawMessage(jsonNull), json.RawMessage(emptyList),
	} {
		items, err := ocpi230http.DecodeList[ocpi230http.Version](data)
		if err != nil || len(items) != noItems {
			t.Errorf("%s: got %v, %v", data, items, err)
		}
	}

	_, err := ocpi230http.DecodeList[ocpi230http.Version](
		json.RawMessage(oneVersion),
	)
	checkRefused(t, err, types.ErrInvalidValue)
}

func TestEncodeList(t *testing.T) {
	t.Parallel()

	version, err := ocpi230http.Decode[ocpi230http.Version](
		json.RawMessage(oneVersion),
	)
	if err != nil {
		t.Fatal(err)
	}

	for want, values := range map[string][]ocpi230http.Version{
		emptyList: nil,
		`[` + oneVersion + `,` + oneVersion + `]`: {
			version.Value, version.Value,
		},
	} {
		text, err := ocpi230http.EncodeList(values)
		if err != nil || string(text) != want {
			t.Errorf(gotWant, text, err, want)
		}
	}
}

// TestEncode_RefusesUnsetFields covers an object that a program did not fill.
func TestEncode_RefusesUnsetFields(t *testing.T) {
	t.Parallel()

	var version ocpi230http.Version

	version.Version = ocpi230http.VersionNumber221

	text, err := ocpi230http.Encode(version)
	if text != nil || !slices.Equal(fieldsOf(err), []string{urlField}) {
		t.Errorf("got %s, %v", text, err)
	}

	text, err = ocpi230http.EncodeList([]ocpi230http.Version{version})
	if text != nil || !slices.Equal(fieldsOf(err), []string{"[0].url"}) {
		t.Errorf("got %s, %v", text, err)
	}
}
