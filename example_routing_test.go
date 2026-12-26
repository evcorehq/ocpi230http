//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
)

// The response goes back to the party that sent the request. Header names
// ignore case.
func ExampleParseRouting() {
	request := http.Header{}
	request.Set("Ocpi-To-Country-Code", "NL")
	request.Set("Ocpi-To-Party-Id", "TNM")
	request.Set("Ocpi-From-Country-Code", "DE")
	request.Set("Ocpi-From-Party-Id", "ABC")

	routing, err := ocpi230http.ParseRouting(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(routing.From, "to", routing.To)

	response := http.Header{}
	ocpi230http.Routing{To: routing.From, From: routing.To}.Write(response)
	fmt.Println(response.Get("Ocpi-To-Party-Id"))
	// Output:
	// DE-ABC to NL-TNM
	// ABC
}
