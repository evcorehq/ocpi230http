//go:build !functional && !integration

package ocpi230http_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	authorization = "Authorization"
	scheme        = "Token "
	// specExample is the header of the spec for the token example-token. Its
	// Base64 text holds a line feed after the token.
	specExample = "Token ZXhhbXBsZS10b2tlbgo="
	encoded     = "ZXhhbXBsZS10b2tlbg=="
	// written is the header for the same token, without the line feed.
	written = scheme + encoded
)

// authorizationOf returns a header with one Authorization value.
func authorizationOf(value string) http.Header {
	header := http.Header{}
	header.Set(authorization, value)

	return header
}

func TestParseAuthorization_AcceptsBase64(t *testing.T) {
	t.Parallel()

	const (
		otherExample = scheme +
			"ZWJmM2IzOTktNzc5Zi00NDk3LTliOWQtYWM2YWQzY2M0NGQyCg=="
		decoded = "ebf3b399-779f-4497-9b9d-ac6ad3cc44d2"
	)

	for value, want := range map[string]string{
		specExample:                       exampleToken,
		otherExample:                      decoded,
		written:                           exampleToken,
		strings.ToLower(scheme) + encoded: exampleToken,
	} {
		got, err := ocpi230http.ParseAuthorization(authorizationOf(value))
		if err != nil || got.Value() != want {
			t.Errorf("%q: got %q, %v", value, got.Value(), err)
		}
	}
}

func TestParseAuthorization_RefusesOtherValues(t *testing.T) {
	t.Parallel()

	encode := base64.StdEncoding.EncodeToString

	for name, value := range map[string]string{
		"another scheme":   "Bearer ZXhhbXBsZS10b2tlbg==",
		"no scheme":        "ZXhhbXBsZS10b2tlbg==",
		"no token":         "Token",
		"empty token":      "Token ",
		"two spaces":       "Token  ZXhhbXBsZS10b2tlbg==",
		"not Base64":       scheme + exampleToken,
		"no padding":       "Token ZXhhbXBsZS10b2tlbg",
		"line feed":        "Token ZXhhbXBs\nZS10b2tlbg==",
		"carriage return":  "Token ZXhhbXBs\rZS10b2tlbg==",
		"only a line feed": scheme + encode([]byte("\n")),
		"two line feeds":   scheme + encode([]byte("a\n\n")),
		"65 characters": scheme + encode(
			[]byte(tooLong),
		),
	} {
		got, err := ocpi230http.ParseAuthorization(authorizationOf(value))
		checkAuthorizationError(t, name, got, err)
	}

	for _, value := range []string{written, ""} {
		twice := authorizationOf(value)
		twice.Add(authorization, value)

		got, err := ocpi230http.ParseAuthorization(twice)
		checkAuthorizationError(t, "twice", got, err)

		if !errors.Is(err, types.ErrInvalidValue) {
			t.Errorf("twice: got %v, want ErrInvalidValue", err)
		}
	}

	got, err := ocpi230http.ParseAuthorization(http.Header{})
	checkAuthorizationError(t, "missing", got, err)

	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("missing: got %v, want ErrEmptyValue", err)
	}
}

// checkAuthorizationError checks that err names the header and holds no text
// that was received, and that token is the zero value.
func checkAuthorizationError(
	t *testing.T,
	name string,
	token ocpi230http.CredentialsToken,
	err error,
) {
	t.Helper()

	validation, ok := errors.AsType[*types.ValidationError](err)
	if !ok || token.Value() != "" {
		t.Errorf("%s: got %q, %v", name, token.Value(), err)

		return
	}

	if validation.Field != authorization ||
		strings.Trim(validation.Value, "*") != "" {
		t.Errorf(
			"%s: got the field %q and the value %q",
			name, validation.Field, validation.Value,
		)
	}
}

func TestCredentialsToken_WriteAuthorization(t *testing.T) {
	t.Parallel()

	header := authorizationOf("Bearer old")
	newToken(t, exampleToken).WriteAuthorization(header)

	want := []string{written}
	if got := header.Values(authorization); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func FuzzParseAuthorization(f *testing.F) {
	for _, seed := range []string{
		specExample, written, "", "Token", "Token ", "Bearer a", "Token a b",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		token, err := ocpi230http.ParseAuthorization(authorizationOf(value))
		if err != nil {
			checkAuthorizationError(t, value, token, err)

			return
		}

		header := http.Header{}
		token.WriteAuthorization(header)

		again, err := ocpi230http.ParseAuthorization(header)
		if err != nil || !again.Equal(token) {
			t.Errorf("%q: got %q, %v", value, again.Value(), err)
		}
	})
}

func BenchmarkParseAuthorization(b *testing.B) {
	header := authorizationOf(specExample)

	for b.Loop() {
		_, _ = ocpi230http.ParseAuthorization(header)
	}
}
