//go:build !unit && !integration

package ocpi230http_test

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
)

// TestStatusCodes_MatchTheSpec compares the constants with the tables of the
// chapter Status codes.
func TestStatusCodes_MatchTheSpec(t *testing.T) {
	t.Parallel()

	chapter, err := os.ReadFile("testdata/spec/status_codes.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	const all = -1

	// A row starts with its code, such as "|2001 |".
	rows := regexp.MustCompile(`(?m)^\|\d{4} `).FindAllString(
		string(chapter), all,
	)

	codes := []ocpi230http.StatusCode{
		ocpi230http.StatusCodeSuccess,
		ocpi230http.StatusCodeClientError,
		ocpi230http.StatusCodeInvalidParameters,
		ocpi230http.StatusCodeNotEnoughInformation,
		ocpi230http.StatusCodeUnknownLocation,
		ocpi230http.StatusCodeUnknownToken,
		ocpi230http.StatusCodeServerError,
		ocpi230http.StatusCodeClientAPIUnusable,
		ocpi230http.StatusCodeUnsupportedVersion,
		ocpi230http.StatusCodeNoMatchingEndpoints,
		ocpi230http.StatusCodeHubError,
		ocpi230http.StatusCodeUnknownReceiver,
		ocpi230http.StatusCodeForwardTimeout,
		ocpi230http.StatusCodeConnectionProblem,
	}

	got := make([]string, len(codes))
	for i, code := range codes {
		got[i] = "|" + code.String() + " "
	}

	if !slices.Equal(got, rows) {
		t.Errorf("got %q, want %q", got, rows)
	}
}
