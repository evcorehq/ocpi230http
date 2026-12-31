package request

import (
	"errors"

	types "github.com/evcorehq/ocpi230types"
)

// OwnerSegments is the number of segments that name the owner in a URL.
const OwnerSegments = 2

const (
	countryCodeName = "country_code"
	partyIdName     = "party_id"

	ciString2Type = "CiString(2)"
	ciString3Type = "CiString(3)"

	countryCodeSegment = 0
	partyIdSegment     = 1
)

// Owner is the party that owns a Client Owned Object.
type Owner struct {
	// CountryCode is country_code.
	CountryCode types.CiString2
	// PartyId is party_id.
	PartyId types.CiString3
}

// ReadOwner returns the owner in the first [OwnerSegments] segments of a path.
// The section is the one that lists the parameters.
//
// It joins the errors of [Read], and a segment that is missing is the same as
// an empty one. The part of the owner that has no fault comes back with the
// error, so that [Owner.Match] can still compare it with the body.
func ReadOwner(section string, segments []string) (Owner, error) {
	var found [OwnerSegments]string

	copy(found[:], segments)

	countryCode, countryErr := Read(
		section, countryCodeParameter(found[countryCodeSegment]),
		types.NewCiString2,
	)
	partyId, partyErr := Read(
		section, partyIdParameter(found[partyIdSegment]),
		types.NewCiString3,
	)

	return Owner{CountryCode: countryCode, PartyId: partyId},
		errors.Join(countryErr, partyErr)
}

// Parameters returns the segments that name the owner.
func (o Owner) Parameters() []Parameter {
	return []Parameter{
		countryCodeParameter(o.CountryCode.Value()),
		partyIdParameter(o.PartyId.Value()),
	}
}

// Match joins the errors of [Match] for the owner in the body of a request.
// The section is the one that lists the parameters.
func (o Owner) Match(section string, inBody Owner) error {
	return errors.Join(
		Match(
			countryCodeName, ciString2Type, section,
			o.CountryCode, inBody.CountryCode,
		),
		Match(
			partyIdName, ciString3Type, section, o.PartyId, inBody.PartyId,
		),
	)
}

// MatchFields joins the errors of [MatchField] for the country_code and the
// party_id in the body of a PATCH.
func (o Owner) MatchFields(section string, body Fields) error {
	return errors.Join(
		MatchField(section, Field{
			Name: countryCodeName, Type: ciString2Type,
			Value: body.Field(countryCodeName),
		}, o.CountryCode, types.NewCiString2),
		MatchField(section, Field{
			Name: partyIdName, Type: ciString3Type,
			Value: body.Field(partyIdName),
		}, o.PartyId, types.NewCiString3),
	)
}

func countryCodeParameter(value string) Parameter {
	return Parameter{
		Name: countryCodeName, Type: ciString2Type, Value: value,
	}
}

func partyIdParameter(value string) Parameter {
	return Parameter{
		Name: partyIdName, Type: ciString3Type, Value: value,
	}
}
