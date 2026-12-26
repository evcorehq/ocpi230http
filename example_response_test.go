//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

func ExampleParseResponse() {
	response, err := ocpi230http.ParseResponse([]byte(`{
		"data": {"version": "2.3.0"},
		"status_code": 1000,
		"timestamp": "2015-06-30T21:59:59Z"
	}`))
	fmt.Println(response.StatusCode.IsSuccess(), string(response.Data), err)

	_, err = ocpi230http.ParseResponse([]byte(`<html>`))
	fmt.Println(errors.Is(err, ocpi230http.ErrInvalidJSON))
	// Output:
	// true {"version": "2.3.0"} <nil>
	// true
}

func ExampleResponse_JSON() {
	timestamp, err := types.NewDateTime("2015-06-30T21:59:59Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	body, err := ocpi230http.Response{
		Data:          nil,
		StatusCode:    ocpi230http.StatusCodeUnknownLocation,
		StatusMessage: nil,
		Timestamp:     timestamp,
		Unknown:       nil,
	}.JSON()
	fmt.Println(string(body), err)
	// Output:
	// {"status_code":2003,"timestamp":"2015-06-30T21:59:59Z"} <nil>
}
