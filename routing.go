package ocpi230http

import (
	"errors"
	"net/http"

	types "github.com/evcorehq/ocpi230types"
)

const (
	noValues = 0

	toCountryCodeHeader   = "OCPI-to-country-code"
	toPartyIdHeader       = "OCPI-to-party-id"
	fromCountryCodeHeader = "OCPI-from-country-code"
	fromPartyIdHeader     = "OCPI-from-party-id"
	countryCodeType       = "CiString(2)"
	partyIdType           = "CiString(3)"
	routingSection        = "Transport and format, Message Routing Headers"
)

// PartyFields holds the fields of a [Party].
type PartyFields struct {
	// CountryCode is the country code of the party, CiString(2), required.
	CountryCode types.CiString2
	// PartyId is the party ID of the party, CiString(3), required.
	PartyId types.CiString3
}

// Party names a party, or a Hub, in the routing headers: its country code and
// its party ID.
//
// Compare two parties with [Party.Equal]: the == operator does not ignore case.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Message Routing Headers.
type Party struct {
	countryCode types.CiString2
	partyId     types.CiString3
}

// NewParty creates a [Party]. It returns an error that joins one
// [*types.ValidationError] for each empty field, which wraps
// [types.ErrEmptyValue].
func NewParty(fields PartyFields) (Party, error) {
	err := errors.Join(
		checkPartyField(
			countryCodeField, countryCodeType, fields.CountryCode.Value(),
		),
		checkPartyField(partyIdField, partyIdType, fields.PartyId.Value()),
	)
	if err != nil {
		return Party{}, err
	}

	return Party{countryCode: fields.CountryCode, partyId: fields.PartyId}, nil
}

// checkPartyField returns an error if value, the value of field, is empty.
func checkPartyField(field, typeName, value string) error {
	if value != "" {
		return nil
	}

	return refused(
		field, typeName, value,
		"a party has a country code and a party ID", routingSection,
	)
}

// CountryCode returns the country code.
func (p Party) CountryCode() types.CiString2 { return p.countryCode }

// PartyId returns the party ID.
func (p Party) PartyId() types.CiString3 { return p.partyId }

// Equal reports whether p and other are the same party, ignoring case.
func (p Party) Equal(other Party) bool {
	return p.countryCode.Equal(other.countryCode) &&
		p.partyId.Equal(other.partyId)
}

// String returns the country code and the party ID, for example "NL-TNM".
func (p Party) String() string {
	return p.countryCode.Value() + "-" + p.partyId.Value()
}

// Routing holds the routing headers of a request or a response of a Functional
// Module, such as Locations.
//
// The spec forbids these headers for the Configuration Modules: Credentials,
// Versions and Hub Client Info.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Message Routing Headers.
type Routing struct {
	// To is the party that the message is sent to. It is nil in an Open
	// Routing Request, where the Hub chooses the party.
	To *Party
	// From is the party that the message is sent from.
	From *Party
}

// ParseRouting returns the routing headers of a request or a response. A pair
// of headers that is missing gives a nil [Party].
//
// The spec says when a pair can be left out: "There are situation/special
// request where some headers can or shall be omitted". That depends on the
// module and on the Hub, so the caller decides.
//
// It returns an error that joins one [*types.ValidationError] for each header
// that wraps:
//   - [types.ErrEmptyValue] if the header is empty, or if it is missing while
//     the other header of the pair is present.
//   - [types.ErrInvalidValue] if the header is present twice, or if its value
//     is not a CiString(2) or a CiString(3).
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Message Routing Headers.
func ParseRouting(header http.Header) (Routing, error) {
	receiver, receiverErr := parseParty(
		header, toCountryCodeHeader, toPartyIdHeader,
	)
	sender, senderErr := parseParty(
		header, fromCountryCodeHeader, fromPartyIdHeader,
	)

	err := errors.Join(receiverErr, senderErr)
	if err != nil {
		return Routing{}, err
	}

	return Routing{To: receiver, From: sender}, nil
}

// parseParty returns the party in the two headers, or nil if both are missing.
func parseParty(
	header http.Header,
	countryCodeHeader, partyIdHeader string,
) (*Party, error) {
	if len(header.Values(countryCodeHeader)) == noValues &&
		len(header.Values(partyIdHeader)) == noValues {
		//nolint:nilnil // ParseRouting says that nil is a missing pair.
		return nil, nil
	}

	countryCode, countryErr := parseRoutingHeader(
		header, countryCodeHeader, countryCodeType, types.NewCiString2,
	)
	partyId, partyErr := parseRoutingHeader(
		header, partyIdHeader, partyIdType, types.NewCiString3,
	)

	err := errors.Join(countryErr, partyErr)
	if err != nil {
		return nil, err
	}

	return &Party{countryCode: countryCode, partyId: partyId}, nil
}

// parseRoutingHeader returns the value of the header name, created with create.
//
//nolint:ireturn // T is a concrete type of ocpi230types.
func parseRoutingHeader[T any](
	header http.Header,
	name, typeName string,
	create func(string) (T, error),
) (T, error) {
	var zero T

	value, err := singleHeader(header, name, typeName, routingSection)
	if err != nil {
		return zero, err
	}

	if value == "" {
		return zero, refused(
			name, typeName, value,
			"the country code and the party ID go together", routingSection,
		)
	}

	created, err := create(value)

	return created, inField(name, err)
}

// Write sets the headers of each party that is not nil. It removes the headers
// of a party that is nil.
func (r Routing) Write(header http.Header) {
	writeParty(header, toCountryCodeHeader, toPartyIdHeader, r.To)
	writeParty(header, fromCountryCodeHeader, fromPartyIdHeader, r.From)
}

// writeParty sets the two headers to party, or removes them if party is nil.
func writeParty(
	header http.Header,
	countryCodeHeader, partyIdHeader string,
	party *Party,
) {
	if party == nil {
		header.Del(countryCodeHeader)
		header.Del(partyIdHeader)

		return
	}

	header.Set(countryCodeHeader, party.countryCode.Value())
	header.Set(partyIdHeader, party.partyId.Value())
}
