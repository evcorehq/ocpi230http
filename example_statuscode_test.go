//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230http"
)

func ExampleNewStatusCode() {
	const (
		received = 2001
		notFound = 404 // An HTTP status code.
	)

	code, err := ocpi230http.NewStatusCode(received)
	fmt.Println(code, code.IsClientError(), err)

	_, err = ocpi230http.NewStatusCode(notFound)
	fmt.Println(err)
	// Output:
	// 2001 true <nil>
	// invalid value (3 bytes): the code must be a number from 1000 to 4999 (int; OCPI 2.3.0, Status codes)
}
