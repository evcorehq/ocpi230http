//go:build !functional && !integration

package ocpi230http

import (
	"encoding/json"
	"slices"
	"testing"
)

// TestBusinessDetails reads and writes each text, and expects the same text.
func TestBusinessDetails(t *testing.T) {
	t.Parallel()

	for _, want := range []string{
		`{"name":"Example"}`,
		`{"name":"a","website":"https://a.b?c&d","logo":{` +
			`"url":"https://a.b/c.png","category":"OWNER","type":"png"}}`,
		`{"name":"a","logo":{"url":"https://a.b/c.png",` +
			`"thumbnail":"https://a.b/d.png","category":"MASCOT",` +
			`"type":"png","width":512,"height":0}}`,
	} {
		dec := &decoder{errs: nil, unknown: nil}
		value, ok := readBusinessDetails(dec, "", json.RawMessage(want))

		got := string(writeBusinessDetails(nil, value))
		if !ok || dec.unknown != nil || got != want {
			t.Errorf("got %s, %v, want %s", got, dec.err(), want)
		}
	}
}

func TestBusinessDetails_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	for text, want := range map[string][]string{
		`[]`:                    {valuePath},
		`{}`:                    {valuePath + ".name"},
		`{"name":"a","logo":1}`: {valuePath + ".logo"},
		`{"name":"a","logo":{"url":"https://a.b","category":"OWNER",` +
			`"type":"png","width":-1}}`: {valuePath + ".logo.width"},
		`{"name":"a","website":"","logo":{"type":"jpegs"}}`: {
			valuePath + ".website", valuePath + ".logo.url",
			valuePath + ".logo.category", valuePath + ".logo.type",
		},
	} {
		dec := &decoder{errs: nil, unknown: nil}
		_, ok := readBusinessDetails(dec, valuePath, json.RawMessage(text))

		err := dec.err()
		if got := faultFields(err); ok || !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %q", text, err, want)
		}
	}
}
