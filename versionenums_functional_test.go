//go:build !unit && !integration

package ocpi230http_test

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
)

// TestVersionEnums_MatchTheSpec parses each value in the tables of the chapter
// Versions, and compares it with the constants.
func TestVersionEnums_MatchTheSpec(t *testing.T) {
	t.Parallel()

	const file = "version_information_endpoint.asciidoc"

	text, err := os.ReadFile("testdata/spec/" + file)
	if err != nil {
		t.Fatal(err)
	}

	chapter := string(text)

	checkEnum(
		t, valuesIn(chapter, "InterfaceRole _enum_", `(?m)^\|([A-Z]+) +\|`),
		ocpi230http.ParseInterfaceRole, ocpi230http.InterfaceRole.IsValid,
		"SENDER", "RECEIVER",
	)
	checkEnum(
		t, valuesIn(chapter, "ModuleID _OpenEnum_", `(?m)>> \|([a-z]+) \|`),
		ocpi230http.ParseModuleID, ocpi230http.ModuleID.IsKnown,
		"cdrs", "chargingprofiles", "commands", "credentials", "hubclientinfo",
		"locations", "sessions", "tariffs", "tokens",
	)
	checkEnum(
		t, valuesIn(chapter, "VersionNumber _OpenEnum_", `(?m)^\|([\d.]+) +\|`),
		ocpi230http.ParseVersionNumber, ocpi230http.VersionNumber.IsKnown,
		"2.0", "2.1", "2.1.1", "2.2", "2.2.1", "2.3.0",
	)
}

// valuesIn returns the text of the first group of pattern in each row of the
// first table after title.
func valuesIn(chapter, title, pattern string) []string {
	const (
		all   = -1
		group = 1
	)

	_, section, _ := strings.Cut(chapter, title)
	table, _, _ := strings.Cut(section, "\n\n\n")
	table, _, _ = strings.Cut(table, "\n[[")

	rows := regexp.MustCompile(pattern).FindAllStringSubmatch(table, all)

	values := make([]string, len(rows))
	for i, row := range rows {
		values[i] = row[group]
	}

	return values
}

// checkEnum checks that values, from the spec, are want, and that parse knows
// each of them.
func checkEnum[T fmt.Stringer](
	t *testing.T,
	values []string,
	parse func(string) (T, error),
	known func(T) bool,
	want ...string,
) {
	t.Helper()

	if !slices.Equal(values, want) {
		t.Errorf("the spec has %q, want %q", values, want)
	}

	for _, value := range values {
		got, err := parse(value)
		if err != nil || !known(got) || got.String() != value {
			t.Errorf("%s: got %v, %v", value, got, err)
		}
	}
}
