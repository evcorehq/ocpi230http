package ocpi230http

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

const (
	tokenField           = "token"
	hubPartyIdField      = "hub_party_id"
	rolesField           = "roles"
	businessDetailsField = "business_details"
	partyIdField         = "party_id"
	countryCodeField     = "country_code"

	credentialsRoleSection = "Credentials, CredentialsRole class"
	ciStringSection        = "Types, CiString"

	// The lengths of the two parts of hub_party_id.
	countryCodeLength = 2
	hubPartyIdLength  = 5
)

// Credentials is the OCPI 2.3.0 Credentials object: what a platform sends to
// another one to register, so that the other one can call it.
//
// Printing a Credentials value does not show the token. The text that [Encode]
// returns does hold it, so do not log that text.
//
// Spec: OCPI 2.3.0 Edition 2, Credentials, Credentials object.
type Credentials struct {
	// Token is token, required: "The credentials token for the other party to
	// authenticate in your system."
	Token CredentialsToken
	// Url is url, required: "The URL to your API versions endpoint."
	Url types.URL
	// HubParty is hub_party_id, optional: "The Hub party of this platform."
	// The JSON field is the country code followed by the party ID, which then
	// must have exactly 3 characters. A platform with the function of a Hub
	// has to set it.
	HubParty *Party
	// Roles is roles, at least one: "List of the roles this platform provides."
	// Each one needs a different combination of Role and Party.
	Roles []CredentialsRole
}

// CredentialsRole is the OCPI 2.3.0 class CredentialsRole: a role that a party
// has on a platform.
//
// Spec: OCPI 2.3.0 Edition 2, Credentials, CredentialsRole class.
type CredentialsRole struct {
	// Role is role, required: "Type of role."
	Role types.Role
	// BusinessDetails is business_details, required: "Details of this party."
	BusinessDetails types.BusinessDetails
	// Party is country_code and party_id, both required: "ISO-3166 alpha-2
	// country code of the country this party is operating in", and the ID of
	// the party "following the ISO-15118 standard".
	Party Party
}

// readCredentials reads a Credentials. No fault holds the token.
func readCredentials(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (Credentials, bool) {
	obj, ok := dec.openObject(
		path, maskUnless(objectStart, raw), "Credentials", credentialsSection,
	)
	if !ok {
		var none Credentials

		return none, false
	}

	return build(obj, Credentials{
		Token:    required(obj, tokenField, readToken),
		Url:      required(obj, urlField, readURL),
		HubParty: optional(obj, hubPartyIdField, readHubParty),
		Roles:    requiredList(obj, rolesField, readCredentialsRole),
	}, checkRoles)
}

// writeCredentials writes a Credentials.
func writeCredentials(buf []byte, value Credentials) []byte {
	obj := startObject(buf)
	writeRequired(obj, tokenField, value.Token.Value(), appendText)
	writeRequired(obj, urlField, value.Url, appendString)
	writeOptional(obj, hubPartyIdField, value.HubParty, writeHubParty)
	writeRequiredList(obj, rolesField, value.Roles, writeCredentialsRole)

	return obj.end()
}

// maskUnless returns raw if it starts with start, and otherwise a mask of the
// same length, so that a fault about the JSON type does not hold a token.
func maskUnless(start byte, raw json.RawMessage) json.RawMessage {
	if raw[firstByte] == start {
		return raw
	}

	return json.RawMessage(mask(string(raw)))
}

// readToken reads the credentials token.
func readToken(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (CredentialsToken, bool) {
	return textOf(
		credentialsTokenType, credentialsSection, NewCredentialsToken,
	)(dec, path, maskUnless(textStart, raw))
}

// checkRoles returns an error if two roles have the same role, party ID and
// country code: "Every role needs a unique combination".
func checkRoles(fields Credentials) (Credentials, error) {
	for index, role := range fields.Roles {
		for _, other := range fields.Roles[:index] {
			if role.Role != other.Role || !role.Party.Equal(other.Party) {
				continue
			}

			return fields, refused(
				indexPath(rolesField, index), "CredentialsRole",
				role.Role.String()+" "+role.Party.String(),
				"each combination of role, party_id and country_code must be "+
					"unique",
				credentialsSection,
			)
		}
	}

	return fields, nil
}

// readHubParty reads a country code and a party ID in one text.
func readHubParty(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (Party, bool) {
	return textOf("CiString(5)", ciStringSection, parseHubParty)(dec, path, raw)
}

// parseHubParty returns the party in text, such as "NLTNM".
func parseHubParty(text string) (Party, error) {
	_, err := types.NewCiString5(text)
	if err != nil || len(text) != hubPartyIdLength {
		return Party{}, refused(
			"", "CiString(5)", text, "the text must be a country code of 2 "+
				"characters and a party ID of 3, in printable ASCII",
			credentialsSection,
		)
	}

	countryCode, _ := types.NewCiString2(text[:countryCodeLength])
	partyId, _ := types.NewCiString3(text[countryCodeLength:])

	return NewParty(PartyFields{CountryCode: countryCode, PartyId: partyId})
}

// writeHubParty writes a country code and a party ID as one text.
func writeHubParty(buf []byte, value Party) []byte {
	return appendText(buf, value.CountryCode().Value()+value.PartyId().Value())
}

// readCredentialsRole reads a CredentialsRole.
func readCredentialsRole(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (CredentialsRole, bool) {
	obj, ok := dec.openObject(
		path, raw, "CredentialsRole", credentialsRoleSection,
	)
	if !ok {
		var none CredentialsRole

		return none, false
	}

	role := required(
		obj, roleField, textOf("Role", "Types, Role enum", types.ParseRole),
	)
	details := required(obj, businessDetailsField, readBusinessDetails)

	return build(obj, PartyFields{
		CountryCode: required(
			obj, countryCodeField,
			textOf(countryCodeType, ciStringSection, types.NewCiString2),
		),
		PartyId: required(
			obj, partyIdField,
			textOf(partyIdType, ciStringSection, types.NewCiString3),
		),
	}, func(fields PartyFields) (CredentialsRole, error) {
		party, err := NewParty(fields)

		return CredentialsRole{
			Role: role, BusinessDetails: details, Party: party,
		}, err
	})
}

// writeCredentialsRole writes a CredentialsRole.
func writeCredentialsRole(buf []byte, value CredentialsRole) []byte {
	obj := startObject(buf)
	writeRequired(obj, roleField, value.Role, appendString)
	writeRequired(
		obj, businessDetailsField, value.BusinessDetails, writeBusinessDetails,
	)
	writeRequired(obj, partyIdField, value.Party.PartyId(), appendString)
	writeRequired(
		obj, countryCodeField, value.Party.CountryCode(), appendString,
	)

	return obj.end()
}
