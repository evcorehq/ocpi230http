//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/url"

	"github.com/evcorehq/ocpi230http"
)

// A server that returns at most 100 objects gives the URL of the next page.
func ExamplePageRequest_NextURL() {
	const maxLimit = 100

	current, err := url.Parse("https://example.com/ocpi/2.3.0/cdrs?limit=2000")
	if err != nil {
		fmt.Println(err)

		return
	}

	page, err := ocpi230http.ParsePageRequest(current.Query())
	fmt.Println(page.Offset(), *page.Limit(), err)
	fmt.Println(page.NextURL(current, maxLimit))
	// Output:
	// 0 2000 <nil>
	// https://example.com/ocpi/2.3.0/cdrs?limit=100&offset=100
}
