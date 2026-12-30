package ocpi230http

import (
	"encoding/base64"
	"net/http"
	"strings"
)

const (
	authorizationHeader  = "Authorization"
	authorizationSection = "Transport and format, Authorization header"
	// authorizationScheme is the literal before the encoded token.
	authorizationScheme = "Token"
	// lineFeed is the character that the examples of the spec encode after
	// the token.
	lineFeed = "\n"
)

// ParseAuthorization returns the credentials token in the Authorization header
// of a request: the literal "Token", one space and the token in Base64.
//
// It drops one line feed at the end of the decoded token. Both examples of the
// spec have one, and a token cannot contain it. The scheme can have any case,
// as in every HTTP header (RFC 9110, section 11.1).
//
// It returns a [*types.ValidationError] with the field Authorization, which
// wraps:
//   - [types.ErrEmptyValue] if the header is missing or empty.
//   - [types.ErrInvalidValue] if the header is present twice, has another form,
//     or holds a text that [NewCredentialsToken] refuses. A token that is not
//     in Base64, which many OCPI 2.1.1 and 2.2 platforms send, is refused too.
//
// The spec asks for the same answer to each of them: "the server SHALL respond
// with an HTTP 401 - Unauthorized status code". The error never holds the value
// of the header.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Authorization header.
func ParseAuthorization(header http.Header) (CredentialsToken, error) {
	values := header.Values(authorizationHeader)
	if len(values) > oneValue {
		return CredentialsToken{}, refusedAuthorization(
			strings.Join(values, valueSeparator),
			"the header must be present once",
		)
	}

	value := header.Get(authorizationHeader)
	scheme, encoded, _ := strings.Cut(value, " ")

	// The decoder skips line breaks, so they are refused here.
	decoded, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || strings.ContainsAny(encoded, "\r\n") ||
		!strings.EqualFold(scheme, authorizationScheme) {
		return CredentialsToken{}, refusedAuthorization(
			value,
			`the value must be "Token", one space and the token in Base64`,
		)
	}

	token, err := NewCredentialsToken(
		strings.TrimSuffix(string(decoded), lineFeed),
	)
	if err != nil {
		return CredentialsToken{}, refusedAuthorization(
			value,
			"the decoded token must have 1 to 64 printable ASCII characters "+
				"and no space",
		)
	}

	return token, nil
}

// refusedAuthorization returns the error for value, the Authorization header.
func refusedAuthorization(value, rule string) error {
	return refused(
		authorizationHeader, "String", mask(value), rule, authorizationSection,
	)
}

// WriteAuthorization sets the Authorization header of a request to the token,
// in Base64. It replaces a value that is already there. Call it only on a token
// that [NewCredentialsToken] or [ParseAuthorization] returned.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Authorization header.
func (t CredentialsToken) WriteAuthorization(header http.Header) {
	header.Set(
		authorizationHeader,
		authorizationScheme+" "+
			base64.StdEncoding.EncodeToString([]byte(t.Value())),
	)
}
