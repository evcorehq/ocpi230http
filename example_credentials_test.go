//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpi230http"
)

// Printing the token gives its length. A field that the spec does not name is
// no error.
func ExampleDecode() {
	credentials, err := ocpi230http.Decode[ocpi230http.Credentials](
		json.RawMessage(`{
			"token": "example-token",
			"url": "https://example.com/ocpi/versions",
			"roles": [{
				"role": "CPO",
				"party_id": "EXA",
				"country_code": "NL",
				"business_details": {"name": "Example Operator", "vat": "1"}
			}]
		}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(credentials.Value.Token)

	for _, role := range credentials.Value.Roles {
		fmt.Println(role.Role, role.Party, role.BusinessDetails.Name())
	}

	for _, field := range credentials.Unknown {
		fmt.Println(field.Path)
	}
	// Output:
	// [13 characters]
	// CPO NL-EXA Example Operator
	// roles[0].business_details.vat
}
