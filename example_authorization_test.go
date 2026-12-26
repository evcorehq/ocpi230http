//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
)

func ExampleParseAuthorization() {
	header := http.Header{}
	header.Set("Authorization", "Token ZXhhbXBsZS10b2tlbg==")

	token, err := ocpi230http.ParseAuthorization(header)
	fmt.Println(token, err)
	fmt.Println(token.Value())
	// Output:
	// [13 characters] <nil>
	// example-token
}

func ExampleCredentialsToken_WriteAuthorization() {
	token, err := ocpi230http.NewCredentialsToken("example-token")
	if err != nil {
		fmt.Println(err)

		return
	}

	header := http.Header{}
	token.WriteAuthorization(header)
	fmt.Println(header.Get("Authorization"))
	// Output:
	// Token ZXhhbXBsZS10b2tlbg==
}
