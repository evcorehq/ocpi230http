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

	const (
		one        = 1
		lastOffset = 999
	)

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

		if inRange(first-one) || inRange(last+one) {
			t.Errorf("the range %v to %v is too wide", first, last)
		}
	}
}

func TestNewStatusCode_RefusesOtherNumbers(t *testing.T) {
	t.Parallel()

	const (
		tooLow  = 999
		tooHigh = 5000
	)

	var zero ocpi230http.StatusCode

	for _, number := range []int{-tooHigh, 0, tooLow, tooHigh} {
		code, err := ocpi230http.NewStatusCode(number)
		if !errors.Is(err, types.ErrInvalidValue) || code != zero {
			t.Errorf("%d: got %v, %v", number, code, err)
		}
	}
}
