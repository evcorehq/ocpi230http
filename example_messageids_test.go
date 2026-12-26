//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
)

// A server repeats the IDs of the request in its response.
func ExampleMessageIDs() {
	request := http.Header{}
	request.Set("X-Request-ID", "6d8f1f6c")
	request.Set("X-Correlation-ID", "0b7a51d2")

	ids, err := ocpi230http.ParseMessageIDs(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	response := http.Header{}
	ids.Write(response)
	fmt.Println(response.Get("X-Request-ID"), response.Get("X-Correlation-ID"))
	// Output:
	// 6d8f1f6c 0b7a51d2
}
