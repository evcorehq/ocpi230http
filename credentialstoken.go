package ocpi230http

import (
	"crypto/subtle"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// Compile-time interface verification.
var (
	_ fmt.Stringer   = (*CredentialsToken)(nil)
	_ fmt.Formatter  = (*CredentialsToken)(nil)
	_ slog.LogValuer = (*CredentialsToken)(nil)
)

const (
	credentialsTokenType = "string(64)"
	credentialsSection   = "Credentials, Credentials object"
	// credentialsTokenMax is the maximum length, in characters.
	credentialsTokenMax = 64
)

// CredentialsToken is a credentials token of OCPI 2.3.0: the secret that a
// platform sends in the Authorization header of each request. It is not a Token
// of the Tokens module.
//
// Only [CredentialsToken.Value] returns the text. Printing or logging the token
// gives its length, also when it is a field of another type.
//
// Compare two tokens with [CredentialsToken.Equal]: the == operator does not
// compile. The zero value has no text and is not a valid token.
//
// Spec: OCPI 2.3.0 Edition 2, Credentials, Credentials object.
type CredentialsToken struct {
	// _ makes == a compile error, because it would compare the pointers.
	_ [0]func()
	// value is a pointer, because fmt prints the unexported fields of a
	// struct without calling their methods. It then prints an address.
	value *string
}

// NewCredentialsToken creates a [CredentialsToken] from its text, without
// Base64.
//
// It returns a [*types.ValidationError] that wraps:
//   - [types.ErrEmptyValue] if value is empty.
//   - [types.ErrInvalidValue] if value has more than 64 characters, or a
//     character outside the range U+0021 to U+007E: "It should only contain
//     printable non-whitespace ASCII characters". The spec says "should", and
//     this package refuses the others.
//
// The error never holds value. Its field Value has the same length.
func NewCredentialsToken(value string) (CredentialsToken, error) {
	if value == "" || len(value) > credentialsTokenMax ||
		strings.ContainsFunc(value, isNotTokenCharacter) {
		return CredentialsToken{}, refused(
			"", credentialsTokenType, mask(value),
			"the token must have 1 to 64 printable ASCII characters and "+
				"no space",
			credentialsSection,
		)
	}

	return CredentialsToken{value: &value}, nil
}

// isNotTokenCharacter reports whether char is outside the range U+0021 to
// U+007E.
func isNotTokenCharacter(char rune) bool {
	return char < '!' || char > '~'
}

// Value returns the text of the token. Do not log it.
func (t CredentialsToken) Value() string {
	if t.value == nil {
		return ""
	}

	return *t.value
}

// Equal reports whether t and other have the same text. Case matters. The time
// it takes does not depend on where two tokens of one length differ.
func (t CredentialsToken) Equal(other CredentialsToken) bool {
	const same = 1

	return subtle.ConstantTimeCompare(
		[]byte(t.Value()), []byte(other.Value()),
	) == same
}

// String returns the length of the token, for example "[36 characters]".
func (t CredentialsToken) String() string {
	return "[" + strconv.Itoa(len(t.Value())) + " characters]"
}

// Format writes the text of String for every verb, so that none of them shows
// the token.
func (t CredentialsToken) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte(t.String()))
}

// LogValue returns the text of String as the value that slog writes.
func (t CredentialsToken) LogValue() slog.Value {
	return slog.StringValue(t.String())
}
