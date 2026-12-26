//go:build !functional && !integration

package gen

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	t.Parallel()

	found, err := findCable(fakeTypes)
	if err != nil {
		t.Fatal(err)
	}

	code, err := render(found, []string{cableType, plugType})
	if err != nil {
		t.Fatal(err)
	}

	// gofmt aligns the values, so compare the words.
	words := strings.Join(strings.Fields(string(code)), " ")

	for _, want := range []string{
		`case *types.Cable: return codec[types.Cable]{` +
			`read: readCable, write: writeCable}`,
		`case *types.Plug: return codec[types.Plug]{` +
			`read: readPlug, write: appendString[types.Plug]}`,
		`openObject(path, raw, "Cable", "Locations, Cable class")`,
		`MaxPower: required(obj, "max_power", readNumber),`,
		`IsNew: optional(obj, "is_new", readBool),`,
		`Plugs: requiredList(obj, "plugs", readPlug),`,
		`Ids: optionalList(obj, "ids", readCiString36),`,
		`writeRequired(obj, "max_power", value.MaxPower(), appendNumber)`,
		`writeOptional(obj, "is_new", value.IsNew(), appendBool)`,
		`writeRequiredList(obj, "plugs", value.Plugs(), appendString)`,
		`writeOptionalList(obj, "ids", value.Ids(), appendString)`,
		`textOf("Plug", "Locations, Plug enum", types.ParsePlug)`,
		`textOf("CiString(36)", "Types, CiString", types.NewCiString36)`,
	} {
		if !strings.Contains(words, want) {
			t.Errorf("the output has no %s:\n%s", want, code)
		}
	}
}
