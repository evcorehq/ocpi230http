//go:build !functional && !integration

package request_test

import (
	"fmt"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// A "/" in an identifier stays inside its segment.
func ExampleURL() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")

	address, err := request.URL(endpoint, []request.Parameter{
		{Name: "country_code", Type: "CiString(2)", Value: "BE"},
		{Name: "party_id", Type: "CiString(3)", Value: "BEC"},
		{Name: "tariff_id", Type: "CiString(36)", Value: "12/A"},
	}, nil)
	fmt.Println(address, err)
	// Output:
	// https://www.server.com/ocpi/2.3.0/tariffs/BE/BEC/12%2FA <nil>
}

// The path is the part of the URL after the endpoint URL.
func ExampleRead() {
	const section = "Tariffs, Receiver Interface, GET Method"

	segments := request.Segments("/BE/BEC/12%2FA")

	owner, err := request.ReadOwner(section, segments)
	fmt.Println(owner.CountryCode, owner.PartyId, err)

	tariffId, err := request.Read(section, request.Parameter{
		Name: "tariff_id", Type: "CiString(36)",
		Value: segments[request.OwnerSegments],
	}, types.NewCiString36)
	fmt.Println(tariffId, err)
	// Output:
	// BE BEC <nil>
	// 12/A <nil>
}

func ExampleReadQuery() {
	query, _ := url.ParseQuery("type=APP_USER")

	tokenType, err := request.ReadQuery(
		"Tokens, Receiver Interface, GET Method", "type", "TokenType",
		query, types.ParseTokenType,
	)
	fmt.Println(tokenType, err)
	// Output:
	// APP_USER <nil>
}

// A PATCH can leave out the owner, but it cannot change it.
func ExampleOwner_MatchFields() {
	const section = "Sessions, Receiver Interface, PATCH Method"

	owner, err := request.ReadOwner(section, []string{"BE", "BEC"})
	if err != nil {
		fmt.Println(err)

		return
	}

	patch, err := ocpi230http.NewPatch[types.Session]([]byte(
		`{"party_id": "TNM", "last_updated": "2026-12-30T08:00:00Z"}`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, fault := range types.ValidationErrors(
		owner.MatchFields(section, patch),
	) {
		fmt.Println(fault.Field, fault.Rule)
	}
	// Output:
	// party_id the value must be the same as in the URL
}
