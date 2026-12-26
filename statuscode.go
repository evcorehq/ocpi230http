package ocpi230http

import (
	"fmt"
	"strconv"

	types "github.com/evcorehq/ocpi230types"
)

// Compile-time interface verification.
var _ fmt.Stringer = StatusCode(0)

// StatusCode is an OCPI status code: the result of a request in the response
// format. It is not the HTTP status code.
//
// Spec: OCPI 2.3.0 Edition 2, Status codes.
type StatusCode int

// The values of [StatusCode], as OCPI 2.3.0 Edition 2 lists them in Status
// codes.
const (
	// StatusCodeSuccess is 1000: "Generic success code".
	StatusCodeSuccess StatusCode = 1000

	// StatusCodeClientError is 2000: "Generic client error".
	StatusCodeClientError StatusCode = 2000
	// StatusCodeInvalidParameters is 2001: "Invalid or missing parameters,
	// for example: missing last_updated field in a PATCH request."
	StatusCodeInvalidParameters StatusCode = 2001
	// StatusCodeNotEnoughInformation is 2002: "Not enough information, for
	// example: Authorization request with too little information."
	StatusCodeNotEnoughInformation StatusCode = 2002
	// StatusCodeUnknownLocation is 2003: "Unknown Location, for example:
	// Command: START_SESSION with unknown location."
	StatusCodeUnknownLocation StatusCode = 2003
	// StatusCodeUnknownToken is 2004: "Unknown Token, for example:
	// 'real-time' authorization of an unknown Token."
	StatusCodeUnknownToken StatusCode = 2004

	// StatusCodeServerError is 3000: "Generic server error".
	StatusCodeServerError StatusCode = 3000
	// StatusCodeClientAPIUnusable is 3001: "Unable to use the client's API."
	StatusCodeClientAPIUnusable StatusCode = 3001
	// StatusCodeUnsupportedVersion is 3002: "Unsupported version".
	StatusCodeUnsupportedVersion StatusCode = 3002
	// StatusCodeNoMatchingEndpoints is 3003: "No matching endpoints or
	// expected endpoints missing between parties."
	StatusCodeNoMatchingEndpoints StatusCode = 3003

	// StatusCodeHubError is 4000: "Generic error" of a Hub.
	StatusCodeHubError StatusCode = 4000
	// StatusCodeUnknownReceiver is 4001: "Unknown receiver (TO address is
	// unknown)".
	StatusCodeUnknownReceiver StatusCode = 4001
	// StatusCodeForwardTimeout is 4002: "Timeout on forwarded request
	// (message is forwarded, but request times out)".
	StatusCodeForwardTimeout StatusCode = 4002
	// StatusCodeConnectionProblem is 4003: "Connection problem (receiving
	// party is not connected)".
	StatusCodeConnectionProblem StatusCode = 4003
)

// noStatusCode is the zero value, which is not a valid code.
const noStatusCode StatusCode = 0

// The first code of each range, and the end of the last range.
const (
	firstSuccess     StatusCode = 1000
	firstClientError StatusCode = 2000
	firstServerError StatusCode = 3000
	firstHubError    StatusCode = 4000
	afterHubErrors   StatusCode = 5000
)

// NewStatusCode returns the [StatusCode] with the number code. It accepts each
// number from 1000 to 4999, also one that the spec does not list, because each
// range has room for custom codes.
//
// It returns a [*types.ValidationError] that wraps [types.ErrInvalidValue] for
// any other number.
func NewStatusCode(code int) (StatusCode, error) {
	status := StatusCode(code)
	if status < firstSuccess || status >= afterHubErrors {
		return noStatusCode, &types.ValidationError{
			Field:   "",
			Type:    "int",
			Value:   strconv.Itoa(code),
			Rule:    "the code must be a number from 1000 to 4999",
			Section: "Status codes",
			Err:     types.ErrInvalidValue,
		}
	}

	return status, nil
}

// IsSuccess reports whether c is in the range 1xxx: "Success".
func (c StatusCode) IsSuccess() bool {
	return firstSuccess <= c && c < firstClientError
}

// IsClientError reports whether c is in the range 2xxx: "The data sent by the
// client can not be processed by the server".
func (c StatusCode) IsClientError() bool {
	return firstClientError <= c && c < firstServerError
}

// IsServerError reports whether c is in the range 3xxx: "The server
// encountered an internal error".
func (c StatusCode) IsServerError() bool {
	return firstServerError <= c && c < firstHubError
}

// IsHubError reports whether c is in the range 4xxx: an error "that a Hub
// encounters while routing messages".
func (c StatusCode) IsHubError() bool {
	return firstHubError <= c && c < afterHubErrors
}

// String returns the number, for example "2001".
func (c StatusCode) String() string { return strconv.Itoa(int(c)) }
