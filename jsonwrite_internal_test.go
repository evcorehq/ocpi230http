//go:build !functional && !integration

package ocpi230http

import (
	"encoding/json"
	"strconv"
	"testing"

	types "github.com/evcorehq/ocpi230types"
)

// writeSample appends value as a JSON object.
func writeSample(buf []byte, value sample) []byte {
	obj := startObject(buf)
	writeRequired(obj, nameField, value.name, appendString)
	writeOptional(obj, "price", value.price, appendNumber)
	writeOptionalList(obj, "counts", value.counts, appendInt)
	writeRequiredList(obj, flagsField, value.flags, strconv.AppendBool)
	writeOptional(obj, "inner", value.inner, writeSample)

	return obj.end()
}

// TestObjectWriter reads and writes each text, and expects the same text.
func TestObjectWriter(t *testing.T) {
	t.Parallel()

	for _, want := range []string{
		`{"name":"a","flags":[true]}`,
		`{"name":"","price":0.1,"counts":[1,-2],"flags":[true,false],` +
			`"inner":{"name":"b","flags":[false]}}`,
	} {
		value, dec := decodeSample(want)

		got := string(writeSample(nil, value))

		err := dec.err()
		if err != nil || got != want {
			t.Errorf("got %s, %v, want %s", got, err, want)
		}
	}
}

// TestObjectWriter_EmptyLists checks that a required list is written.
func TestObjectWriter_EmptyLists(t *testing.T) {
	t.Parallel()

	name, err := types.NewCiString3("a")

	got := string(writeSample(nil, sample{
		name: name, price: nil, counts: []int{}, flags: nil, inner: nil,
	}))
	if want := `{"name":"a","flags":[]}`; err != nil || got != want {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestAppendText(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"":                 `""`,
		"https://a.b?c&d=": `"https://a.b?c&d="`,
		"\"\\/":            `"\"\\/"`,
		"\x00\n\x1f\x7f":   `"\u0000\u000a\u001f` + "\x7f\"",
		"é€🔌":              `"é€🔌"`,
		"a\xffb":           "\"a\ufffdb\"",
	} {
		if got := string(appendText(nil, text)); got != want {
			t.Errorf("%q: got %s, want %s", text, got, want)
		}
	}
}

// FuzzAppendText checks that encoding/json reads the text back.
func FuzzAppendText(f *testing.F) {
	f.Add("a\"\\\n\u2028é")
	f.Add("\xff")

	f.Fuzz(func(t *testing.T, text string) {
		var got, want string

		reference, err := json.Marshal(text)
		if err != nil {
			t.Fatal(err)
		}

		err = json.Unmarshal(reference, &want)
		if err != nil {
			t.Fatal(err)
		}

		err = json.Unmarshal(appendText(nil, text), &got)
		if err != nil || got != want {
			t.Errorf("got %q, %v, want %q", got, err, want)
		}
	})
}
