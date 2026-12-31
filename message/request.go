package message

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	requestFormatSection = "Transport and format, Request format"
	noBytes              = 0
)

// Request is a request of a module. The library of the module has the types
// that implement it.
type Request interface {
	// Method returns the HTTP method, such as "GET".
	Method() string
	// URL returns the URL of the request. The endpoint is the URL of the module
	// in the version details of the other platform.
	URL(endpoint types.URL) (string, error)
	// Body returns the JSON of the body, or nil if the request has none.
	Body() json.RawMessage
}

// RequestFields holds the parts of an HTTP request. Each one is required.
type RequestFields struct {
	// Endpoint is the URL of the module in the version details of the other
	// platform. Check first that its scheme is "https": the request holds the
	// token, and [NewRequest] accepts any scheme.
	Endpoint types.URL
	// Token is the credentials token that the other platform gave.
	Token ocpi230http.CredentialsToken
	// Headers holds the message IDs and the parties.
	Headers Headers
	// Request is the request of the module.
	Request Request
}

// NewRequest creates the complete HTTP request: the method, the URL, the
// headers and the body. Send it with any [http.Client].
//
// The spec protects the interfaces "with SSL", but this function does not check
// the scheme of the endpoint URL. With "http", anyone on the network can read
// the token.
//
// It returns an error that joins one [*types.ValidationError] for each fault: a
// Request, a token, an ID or a party that was never set, and those of the URL.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Request format.
func NewRequest(
	ctx context.Context, fields RequestFields,
) (*http.Request, error) {
	if fields.Request == nil {
		return nil, missing("request", "Request", requestFormatSection)
	}

	var tokenErr error
	if fields.Token.Value() == noText {
		tokenErr = missing(
			"Authorization", "credentials token",
			"Transport and format, Authorization header",
		)
	}

	address, urlErr := fields.Request.URL(fields.Endpoint)

	err := errors.Join(tokenErr, fields.Headers.check(), urlErr)
	if err != nil {
		return nil, err
	}

	body := fields.Request.Body()

	created, err := http.NewRequestWithContext(
		ctx, fields.Request.Method(), address, bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("create the HTTP request: %w", err)
	}

	fields.Token.WriteAuthorization(created.Header)
	fields.Headers.write(created.Header)

	if body != nil {
		created.Header.Set(contentTypeHeader, jsonMediaType)
	}

	return created, nil
}

// Parser reads a request to an interface of a module. The path is the escaped
// part of the URL after the endpoint URL. The body is nil for a method that has
// none.
type Parser[R any] func(
	method, path string, query url.Values, body json.RawMessage,
) (R, error)

// ReadRequest reads an HTTP request with parse. The library of a module calls
// it. The URL of received must hold only the part after the endpoint URL, which
// [http.StripPrefix] gives.
//
// It reads the whole body of a POST, a PUT and a PATCH. Limit its size first,
// with [http.MaxBytesReader]. If the body cannot be read, it returns only an
// error that wraps that of the body, for example a [*http.MaxBytesError].
//
// If parse returns [ocpi230http.ErrUnknownRequest] or
// [ocpi230http.ErrMethodNotAllowed], it returns only that error. Otherwise it
// joins the error of parse with one [*types.ValidationError] for each of these
// faults:
//   - a query that is not valid, such as "date_from=%zz". [url.URL.Query]
//     leaves out such a parameter, so without the error a list would have no
//     filter.
//   - a body without the Content-Type "application/json". The spec says that it
//     "SHALL be set".
//
// With an error, the request is the zero value of R. It does not read the other
// headers: [ParseHeaders] and [ocpi230http.ParseAuthorization] do.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Request format.
//
//nolint:ireturn // The parser decides the type.
func ReadRequest[R any](
	received *http.Request, parse Parser[R],
) (R, error) {
	var none R

	body, err := readBody(received)
	if err != nil {
		return none, err
	}

	found, err := parse(
		received.Method, received.URL.EscapedPath(), received.URL.Query(), body,
	)
	if errors.Is(err, ocpi230http.ErrUnknownRequest) ||
		errors.Is(err, ocpi230http.ErrMethodNotAllowed) {
		return none, err
	}

	var typeErr error
	if len(body) != noBytes {
		typeErr = checkContentType(received.Header, requestFormatSection)
	}

	err = errors.Join(checkQuery(received.URL.RawQuery), err, typeErr)
	if err != nil {
		return none, err
	}

	return found, nil
}

// readBody returns the body of received, or nil if it or its method has none.
func readBody(received *http.Request) (json.RawMessage, error) {
	switch received.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return readAll(received.Body)
	default:
		return nil, nil
	}
}

// readAll returns the text of body, or nil if body is nil. A server and a
// client always set a body, but a message that a program creates can have none.
func readAll(body io.Reader) ([]byte, error) {
	if body == nil {
		return nil, nil
	}

	text, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("read the body: %w", err)
	}

	return text, nil
}

// checkQuery returns an error if query is not valid.
func checkQuery(query string) error {
	_, err := url.ParseQuery(query)
	if err == nil {
		return nil
	}

	// err is left out, because its text holds a part of the value.
	return &types.ValidationError{
		Field: "query", Type: "URL query", Value: query,
		Rule:    "each parameter must be valid in a URL",
		Section: requestFormatSection, Err: types.ErrInvalidValue,
	}
}
