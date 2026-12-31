//go:build !functional && !integration

package request_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	ownerSection = "Sessions, Receiver Interface, PUT Method"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	countryCode     = "BE"
	partyId         = "BEC"
)

// errBody is the fault that ocpi230http.NewPatch found in a body.
var errBody = errors.New("the body has no last_updated")

// newOwner returns the owner in a path.
func newOwner(t *testing.T, segments ...string) request.Owner {
	t.Helper()

	owner, err := request.ReadOwner(ownerSection, segments)
	if err != nil {
		t.Fatal(err)
	}

	return owner
}

// checkOwnerFaults checks that err holds one error for each of fields, in
// order, that wraps sentinel and names ownerSection.
func checkOwnerFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel) &&
				fault.Section == ownerSection
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

func TestOwner_ReadsItsParameters(t *testing.T) {
	t.Parallel()

	got := newOwner(t, countryCode, partyId, "LOC1").Parameters()
	want := []request.Parameter{
		{Name: countryCodeName, Type: "CiString(2)", Value: countryCode},
		{Name: partyIdName, Type: "CiString(3)", Value: partyId},
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for _, segments := range [][]string{nil, {""}, {"", ""}} {
		_, err := request.ReadOwner(ownerSection, segments)
		checkOwnerFaults(
			t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		)
	}
}

func TestReadOwner_KeepsThePartWithoutAFault(t *testing.T) {
	t.Parallel()

	got, err := request.ReadOwner(ownerSection, []string{"BEL", partyId})
	checkFaults(t, err, types.ErrInvalidValue, countryCodeName)

	if got.CountryCode.Value() != "" || got.PartyId.Value() != partyId {
		t.Errorf("got %v", got)
	}
}

func TestOwner_Match(t *testing.T) {
	t.Parallel()

	owner := newOwner(t, countryCode, partyId)

	err := owner.Match(ownerSection, newOwner(t, "be", "bec"))
	if err != nil {
		t.Errorf("got %v for another case", err)
	}

	err = owner.Match(ownerSection, newOwner(t, "NL", "TNM"))
	checkOwnerFaults(
		t, err, types.ErrInvalidValue, countryCodeName, partyIdName,
	)
}

func TestOwner_MatchFields(t *testing.T) {
	t.Parallel()

	owner := newOwner(t, countryCode, partyId)

	for body, faults := range map[string][]string{
		`{}`:                                     nil,
		`{"country_code":null}`:                  nil,
		`{"country_code":"be","party_id":"bec"}`: nil,
		`{"country_code":"NL","party_id":"TNM"}`: {
			countryCodeName, partyIdName,
		},
		`{"country_code":1}`: {countryCodeName},
	} {
		fields := request.RefusedFields([]byte(body), errBody)
		err := owner.MatchFields(ownerSection, fields)
		checkOwnerFaults(t, err, types.ErrInvalidValue, faults...)
	}
}

func TestMatchField_DoesNotCheckAFieldWithoutAValue(t *testing.T) {
	t.Parallel()

	for _, value := range []json.RawMessage{nil, []byte("null")} {
		err := request.MatchField(
			ownerSection,
			request.Field{Name: locationName, Type: idType, Value: value},
			newId(t, locationId), types.NewCiString36,
		)
		if err != nil {
			t.Errorf("%s: got %v", value, err)
		}
	}
}

func TestRefusedFields_NeedsAnObjectThatWasRefused(t *testing.T) {
	t.Parallel()

	object := json.RawMessage(`{"country_code":"NL"}`)

	for _, got := range []request.RawFields{
		request.RefusedFields(object, nil),
		request.RefusedFields(object, ocpi230http.ErrInvalidJSON),
		request.RefusedFields(json.RawMessage(`[]`), errBody),
	} {
		if got != nil {
			t.Errorf("got %v, want nil", got)
		}
	}
}

func TestCloneUnknown_SharesNoBytes(t *testing.T) {
	t.Parallel()

	value := json.RawMessage(`"b"`)
	fields := []ocpi230http.UnknownField{{Path: "a", Value: value}}
	want := []ocpi230http.UnknownField{{Path: "a", Value: []byte(`"b"`)}}

	cloned := request.CloneUnknown(fields)

	copy(value, `"c"`)

	if !reflect.DeepEqual(cloned, want) {
		t.Errorf("got %v, want %v", cloned, want)
	}

	if request.CloneUnknown(nil) != nil {
		t.Error("a copy of nil is not nil")
	}
}
