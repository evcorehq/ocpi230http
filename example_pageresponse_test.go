//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
)

// A client follows the link until a page has none.
func ExampleParsePageResponse() {
	header := http.Header{}
	header.Set("Link", `<https://example.com/cdrs?offset=100>; rel="next"`)
	header.Set("X-Total-Count", "250")

	page, err := ocpi230http.ParsePageResponse(header)
	fmt.Println(page.Next, *page.TotalCount, err)
	fmt.Println("X-Limit is missing:", page.Limit == nil)
	// Output:
	// https://example.com/cdrs?offset=100 250 <nil>
	// X-Limit is missing: true
}
