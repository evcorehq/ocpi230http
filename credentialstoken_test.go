//go:build !functional && !integration

package ocpi230http_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	exampleToken = "example-token"
	// longest is a token of the maximum length, 64 characters.
	longest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	tooLong = longest + "a"
)

// newToken returns the token with the text value.
func newToken(t *testing.T, value string) ocpi230http.CredentialsToken {
	t.Helper()

	token, err := ocpi230http.NewCredentialsToken(value)
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func TestNewCredentialsToken_AcceptsPrintableText(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"!", "~", exampleToken, longest,
	} {
		if got := newToken(t, value).Value(); got != value {
			t.Errorf("got %q, want %q", got, value)
		}
	}
}

func TestNewCredentialsToken_RefusesOtherText(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"a b", "a\n", "\x7f", "é", tooLong,
	} {
		got, err := ocpi230http.NewCredentialsToken(value)
		if !errors.Is(err, types.ErrInvalidValue) || got.Value() != "" {
			t.Errorf("%q: got %v, want ErrInvalidValue", value, err)
		}
	}

	_, err := ocpi230http.NewCredentialsToken("")
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v, want ErrEmptyValue", err)
	}
}

func TestCredentialsToken_Equal(t *testing.T) {
	t.Parallel()

	token := newToken(t, exampleToken)
	if !token.Equal(newToken(t, exampleToken)) {
		t.Error("the same text is not equal")
	}

	var zero ocpi230http.CredentialsToken

	other := newToken(t, strings.ToUpper(exampleToken))
	if token.Equal(other) || token.Equal(zero) {
		t.Error("another text is equal")
	}
}

// TestCredentialsToken_IsNeverPrinted also covers a token in an unexported
// field, where fmt cannot call the methods of the token.
func TestCredentialsToken_IsNeverPrinted(t *testing.T) {
	t.Parallel()

	token := newToken(t, exampleToken)
	inside := struct{ token ocpi230http.CredentialsToken }{token: token}

	var printed bytes.Buffer

	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		fmt.Fprintf(&printed, verb+verb+verb, token, &token, inside)
	}

	logger := slog.New(slog.NewTextHandler(&printed, nil))
	logger.Info("text", "token", token, "inside", inside)

	logger = slog.New(slog.NewJSONHandler(&printed, nil))
	logger.Info("json", "token", token, "inside", inside)

	//nolint:staticcheck // The test proves that the output has no token.
	encoded, err := json.Marshal(token)
	if err != nil {
		t.Fatal(err)
	}

	_, _ = printed.Write(encoded)

	hexToken := fmt.Sprintf("%x", exampleToken)
	if text := printed.String(); strings.Contains(text, exampleToken) ||
		strings.Contains(text, hexToken) {
		t.Errorf("the token is in %s", text)
	}

	const want = "[13 characters]"
	if got := token.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCredentialsToken_IsNotInTheError(t *testing.T) {
	t.Parallel()

	const refusedToken = exampleToken + " "

	_, err := ocpi230http.NewCredentialsToken(refusedToken)

	validation, ok := errors.AsType[*types.ValidationError](err)
	if !ok {
		t.Fatalf("got %v, want a *ValidationError", err)
	}

	if strings.Contains(validation.Value, exampleToken) ||
		len(validation.Value) != len(refusedToken) {
		t.Errorf("got the value %q, want a mask", validation.Value)
	}
}
