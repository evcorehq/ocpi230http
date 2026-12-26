//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

// TestStatusCode_Ranges also covers custom codes, such as 1950.
func TestStatusCode_Ranges(t *testing.T) {
	t.Parallel()

	const lastOffset = 999

	for first, inRange := range map[ocpi230http.StatusCode]func(
		ocpi230http.StatusCode,
	) bool{
		ocpi230http.StatusCodeSuccess:     ocpi230http.StatusCode.IsSuccess,
		ocpi230http.StatusCodeClientError: ocpi230http.StatusCode.IsClientError,
		ocpi230http.StatusCodeServerError: ocpi230http.StatusCode.IsServerError,
		ocpi230http.StatusCodeHubError:    ocpi230http.StatusCode.IsHubError,
	} {
		last, err := ocpi230http.NewStatusCode(int(first) + lastOffset)
		if err != nil || !inRange(first) || !inRange(last) {
			t.Errorf("%v to %v is not one range: %v", first, last, err)
		}

		if inRange(first-1) || inRange(last+1) {
			t.Errorf("the range %v to %v is too wide", first, last)
		}
	}
}

func TestNewStatusCode_RefusesOtherNumbers(t *testing.T) {
	t.Parallel()

	var zero ocpi230http.StatusCode

	for _, number := range []int{-1000, 0, 200, 999, 5000} {
		code, err := ocpi230http.NewStatusCode(number)
		if !errors.Is(err, types.ErrInvalidValue) || code != zero {
			t.Errorf("%d: got %v, %v", number, code, err)
		}
	}
}
