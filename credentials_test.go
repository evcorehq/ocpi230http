//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	rolesField = "roles"

	quote       = `"`
	quotedToken = quote + exampleToken + quote
	tokenAndURL = `{"token":` + quotedToken + `,"url":"https://a.b/versions",`
	partyExa    = "EXA"
	business    = `{"name":"Example"}`
	oneRole     = `{"role":"CPO","business_details":` + business +
		`,"party_id":"` + partyExa + `","country_code":"NL"}`
	hubCredentials = tokenAndURL + `"hub_party_id":"DEHUB","roles":[` +
		oneRole + `]}`
)

// decodeCredentials reads text as a Credentials.
func decodeCredentials(
	text string,
) (ocpi230http.Decoded[ocpi230http.Credentials], error) {
	return ocpi230http.Decode[ocpi230http.Credentials](json.RawMessage(text))
}

func TestCredentials_ReadsWhatEncodeWrites(t *testing.T) {
	t.Parallel()

	got, err := decodeCredentials(hubCredentials)
	if err != nil || got.Unknown != nil {
		t.Fatal(got.Unknown, err)
	}

	role := got.Value.Roles[first]
	if !got.Value.Token.Equal(newToken(t, exampleToken)) ||
		got.Value.HubParty.String() != "DE-HUB" ||
		role.Role != types.RoleCPO || role.Party.String() != "NL-EXA" ||
		role.BusinessDetails.Name().Value() != "Example" {
		t.Errorf("got %v", got.Value)
	}

	text, err := ocpi230http.Encode(got.Value)
	if err != nil || string(text) != hubCredentials {
		t.Errorf(gotWant, text, err, hubCredentials)
	}
}

func TestCredentials_ReportsEveryFault(t *testing.T) {
	t.Parallel()

	const roleAt = "roles[0]"

	for text, want := range map[string][]string{
		"{}":                         {"token", urlField, rolesField},
		tokenAndURL + `"roles":[]}`:  {rolesField},
		tokenAndURL + `"roles":[7]}`: {roleAt},
		tokenAndURL + `"roles":[{}]}`: {
			roleAt + ".role", roleAt + ".business_details",
			roleAt + ".country_code", roleAt + ".party_id",
		},
		strings.Replace(hubCredentials, partyExa, "", oneItem): {
			roleAt + ".party_id",
		},
		strings.Replace(hubCredentials, "DEHUB", "DEHU", oneItem): {
			"hub_party_id",
		},
		strings.Replace(hubCredentials, business, "[]", oneItem): {
			roleAt + ".business_details",
		},
	} {
		_, err := decodeCredentials(text)
		if fields := fieldsOf(err); !slices.Equal(fields, want) {
			t.Errorf("%s: got %v, want %q", text, err, want)
		}
	}
}

// TestCredentials_RolesAreUnique also covers party IDs that differ only in
// case, which are the same.
func TestCredentials_RolesAreUnique(t *testing.T) {
	t.Parallel()

	for other, want := range map[string][]string{
		oneRole: {"roles[1]"},
		strings.Replace(oneRole, partyExa, "exa", oneItem): {"roles[1]"},
		strings.Replace(oneRole, partyExa, "EXB", oneItem): nil,
		strings.Replace(oneRole, "CPO", "EMSP", oneItem):   nil,
	} {
		_, err := decodeCredentials(
			tokenAndURL + `"roles":[` + oneRole + "," + other + "]}",
		)
		if fields := fieldsOf(err); !slices.Equal(fields, want) {
			t.Errorf("%s: got %v, want %q", other, err, want)
		}
	}
}

// TestCredentials_NeverShowTheToken covers the verbs of fmt, and faults about a
// token in the wrong place.
func TestCredentials_NeverShowTheToken(t *testing.T) {
	t.Parallel()

	got, err := decodeCredentials(hubCredentials)
	if err != nil {
		t.Fatal(err)
	}

	var shown strings.Builder

	_, _ = fmt.Fprintf(&shown, "%v %+v %#v", got, got.Value, got.Value)

	for _, text := range []string{
		quotedToken,
		"[" + quotedToken + "]",
		strings.Replace(
			hubCredentials, quotedToken, "["+quotedToken+"]",
			oneItem,
		),
		strings.Replace(
			hubCredentials, exampleToken, exampleToken+" ", oneItem,
		),
	} {
		_, err = decodeCredentials(text)
		if err == nil {
			t.Errorf("%s: no error", text)
		}

		for _, fault := range types.ValidationErrors(err) {
			shown.WriteString(fault.Error() + fault.Value)
		}
	}

	if strings.Contains(shown.String(), exampleToken) {
		t.Errorf("the token is in %s", shown.String())
	}
}

// TestEncode_RefusesEmptyCredentials covers an object that a program did not
// fill.
func TestEncode_RefusesEmptyCredentials(t *testing.T) {
	t.Parallel()

	var credentials ocpi230http.Credentials

	text, err := ocpi230http.Encode(credentials)
	if want := []string{"token", urlField, rolesField}; text != nil ||
		!slices.Equal(fieldsOf(err), want) {
		t.Errorf("got %s, %v, want %q", text, err, want)
	}
}
