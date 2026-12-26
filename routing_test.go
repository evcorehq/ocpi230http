//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	toCountryCode   = "OCPI-to-country-code"
	toPartyId       = "OCPI-to-party-id"
	fromCountryCode = "OCPI-from-country-code"
	fromPartyId     = "OCPI-from-party-id"
	netherlands     = "NL"
	exampleParty    = "TNM"
	germany         = "DE"
	otherParty      = "ABC"
)

// newParty returns the party with these IDs.
func newParty(t *testing.T, countryCode, partyId string) ocpi230http.Party {
	t.Helper()

	country, countryErr := types.NewCiString2(countryCode)
	identifier, partyErr := types.NewCiString3(partyId)
	party, err := ocpi230http.NewParty(ocpi230http.PartyFields{
		CountryCode: country, PartyId: identifier,
	})

	err = errors.Join(countryErr, partyErr, err)
	if err != nil {
		t.Fatal(err)
	}

	return party
}

func TestNewParty_RefusesEmptyFields(t *testing.T) {
	t.Parallel()

	var empty ocpi230http.PartyFields

	_, err := ocpi230http.NewParty(empty)
	if !errors.Is(err, types.ErrEmptyValue) ||
		!slices.Equal(fieldsOf(err), []string{"country_code", "party_id"}) {
		t.Errorf("got %v", err)
	}
}

func TestParty_EqualIgnoresCase(t *testing.T) {
	t.Parallel()

	party := newParty(t, netherlands, exampleParty)
	if !party.Equal(newParty(t, "nl", "tnm")) {
		t.Error("the case counts")
	}

	if party.Equal(newParty(t, germany, exampleParty)) ||
		party.Equal(newParty(t, netherlands, otherParty)) {
		t.Error("another party is equal")
	}
}

func TestParseRouting_ReadsWhatWriteWrites(t *testing.T) {
	t.Parallel()

	receiver := newParty(t, netherlands, exampleParty)
	sender := newParty(t, germany, otherParty)

	header := http.Header{}
	ocpi230http.Routing{To: &receiver, From: &sender}.Write(header)

	got, err := ocpi230http.ParseRouting(header)
	if err != nil || got.To == nil || got.From == nil {
		t.Fatalf("got %v, %v", got, err)
	}

	if *got.To != receiver || *got.From != sender ||
		got.To.CountryCode().Value() != netherlands ||
		got.To.PartyId().Value() != exampleParty {
		t.Errorf("got %v and %v", got.To, got.From)
	}
}

// TestParseRouting_OpenRoutingRequest covers "the TO headers in the request
// from the requesting party to the Hub MUST be omitted".
func TestParseRouting_OpenRoutingRequest(t *testing.T) {
	t.Parallel()

	sender := newParty(t, netherlands, exampleParty)
	header := headerOf(map[string]string{
		toCountryCode: germany, toPartyId: otherParty,
	})
	ocpi230http.Routing{To: nil, From: &sender}.Write(header)

	got, err := ocpi230http.ParseRouting(header)
	if err != nil || got.To != nil || got.From == nil {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestParseRouting_RefusesBadHeaders(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		header map[string]string
		want   []string
		kind   error
	}{
		"half a pair": {
			header: map[string]string{toPartyId: exampleParty},
			want:   []string{toCountryCode}, kind: types.ErrEmptyValue,
		},
		"empty": {
			header: map[string]string{
				fromCountryCode: "", fromPartyId: exampleParty,
			},
			want: []string{fromCountryCode}, kind: types.ErrEmptyValue,
		},
		"too long, in both pairs": {
			header: map[string]string{
				toCountryCode: "NLD", toPartyId: exampleParty,
				fromCountryCode: netherlands, fromPartyId: "TNMO",
			},
			want: []string{toCountryCode, fromPartyId},
			kind: types.ErrInvalidValue,
		},
	} {
		got, err := ocpi230http.ParseRouting(headerOf(test.header))
		if !errors.Is(err, test.kind) ||
			!slices.Equal(fieldsOf(err), test.want) || got.To != nil {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
}

func TestParseRouting_RefusesTwoValues(t *testing.T) {
	t.Parallel()

	header := headerOf(map[string]string{
		toCountryCode: netherlands, toPartyId: exampleParty,
	})
	header[http.CanonicalHeaderKey(toPartyId)] = []string{
		exampleParty, otherParty,
	}

	_, err := ocpi230http.ParseRouting(header)
	if !errors.Is(err, types.ErrInvalidValue) ||
		!slices.Equal(fieldsOf(err), []string{toPartyId}) {
		t.Errorf("got %v, want ErrInvalidValue", err)
	}
}

func FuzzParseRouting(f *testing.F) {
	f.Add(netherlands, exampleParty)
	f.Add("", exampleParty)
	f.Add("NLD", "\n")

	f.Fuzz(func(t *testing.T, countryCode, partyId string) {
		got, err := ocpi230http.ParseRouting(headerOf(map[string]string{
			toCountryCode: countryCode, toPartyId: partyId,
		}))
		header := http.Header{}
		got.Write(header)

		again, againErr := ocpi230http.ParseRouting(header)
		if againErr != nil || (got.To == nil) != (err != nil) ||
			fmt.Sprint(again.To) != fmt.Sprint(got.To) {
			t.Errorf("%v, %v became %v, %v", got.To, err, again.To, againErr)
		}
	})
}
