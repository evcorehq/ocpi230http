//go:build !functional && !integration

package ocpi230http_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
)

// Example reads the answer to GET /ocpi/versions, as a platform does before it
// registers. The headers and the body come from any HTTP client. The second
// version has no URL: DecodeList reports it and keeps the good one.
func Example() {
	header := http.Header{}
	header.Set("X-Request-ID", "request-1")
	header.Set("X-Correlation-ID", "correlation-1")

	body := []byte(`{
		"data": [
			{"version": "2.3.0", "url": "https://cpo.example/ocpi/2.3.0"},
			{"version": "2.2.1"}
		],
		"status_code": 1000,
		"timestamp": "2026-12-28T10:00:00Z"
	}`)

	ids, err := ocpi230http.ParseMessageIDs(header)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := ocpi230http.ParseResponse(body)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(ids.RequestId(), response.StatusCode.IsSuccess())

	versions, err := ocpi230http.DecodeList[ocpi230http.Version](response.Data)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, item := range versions {
		if item.Err != nil {
			fmt.Println("refused:", item.Err)

			continue
		}

		fmt.Println(item.Value.Version, item.Value.Url)
	}
	// Output:
	// request-1 true
	// 2.3.0 https://cpo.example/ocpi/2.3.0
	// refused: url: value cannot be empty: the field must be present (required field; OCPI 2.3.0, Versions module, Version class)
}
