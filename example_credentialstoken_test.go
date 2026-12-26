//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230http"
)

func ExampleNewCredentialsToken() {
	token, err := ocpi230http.NewCredentialsToken("example-token")
	fmt.Println(token, err)
	fmt.Println(token.Value())
	// Output:
	// [13 characters] <nil>
	// example-token
}
