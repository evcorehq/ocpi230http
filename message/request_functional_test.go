//go:build !unit && !integration

package message_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	server        = "https://www.server.com"
	endpointPath  = "/ocpi/2.3.0/tokens"
	requestId     = "request-1"
	correlationId = "correlation-1"
	requestIdName = "X-Request-ID"
	jsonType      = "application/json"
	contentType   = "Content-Type"
	queryField    = "query"
	pathField     = "path"
	rootPath      = "/"
	wantFormat    = "got %v, want %v"
	noItems       = 0
	jsonBody      = `{"valid":false}`
	// hardPath has an identifier with a "/", a "?" and a "%".
	hardPath = "/NL/TNM/A%2Fb%3Fc%25"
)

// call is a request with the parts that a parser gets.
type call struct {
	method string
	path   string
	query  url.Values
	body   json.RawMessage
}

func (c call) Method() string        { return c.method }
func (c call) Body() json.RawMessage { return c.body }

func (c call) URL(endpoint types.URL) (string, error) {
	address, err := request.URL(endpoint, nil, nil)
	if err != nil {
		return "", err
	}

	address += c.path
	if len(c.query) != noItems {
		address += "?" + c.query.Encode()
	}

	return address, nil
}

// readRequest reads received with parse, on an interface where a POST, a PUT
// and a PATCH have a body.
//
//nolint:ireturn // A parser of a module returns an interface.
func readRequest(received *http.Request) (message.Request, error) {
	return message.ReadRequest(
		received, parse, http.MethodPost, http.MethodPut, http.MethodPatch,
	)
}

// parse returns the call, or one of the errors of a parser for some paths.
//
//nolint:ireturn // A parser of a module returns an interface.
func parse(
	method, path string, query url.Values, body json.RawMessage,
) (message.Request, error) {
	switch path {
	case "/unknown":
		return nil, ocpi230http.ErrUnknownRequest
	case "/method":
		return nil, ocpi230http.ErrMethodNotAllowed
	case "/wrong":
		return call{}, &types.ValidationError{
			Field: pathField, Type: "", Value: path, Rule: "",
			Section: "", Err: types.ErrInvalidValue,
		}
	default:
		return call{
			method: method, path: path, query: query, body: body,
		}, nil
	}
}

// need returns value, or stops the test if there is an error.
func need[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

// party returns the party with the country code and the party ID.
func party(t *testing.T, countryCode, partyId string) *ocpi230http.Party {
	t.Helper()

	created := need[ocpi230http.Party](t)(ocpi230http.NewParty(
		ocpi230http.PartyFields{
			CountryCode: need[types.CiString2](t)(
				types.NewCiString2(countryCode),
			),
			PartyId: need[types.CiString3](t)(types.NewCiString3(partyId)),
		},
	))

	return &created
}

// newHeaders returns the headers of a request from a CPO to an eMSP.
func newHeaders(t *testing.T) message.Headers {
	t.Helper()

	return message.Headers{
		IDs: need[ocpi230http.MessageIDs](t)(ocpi230http.NewMessageIDs(
			ocpi230http.MessageIDsFields{
				RequestId: requestId, CorrelationId: correlationId,
			},
		)),
		Routing: ocpi230http.Routing{
			To: party(t, "NL", "TNM"), From: party(t, "BE", "BEC"),
		},
	}
}

// noHeaders returns the headers that were never set.
func noHeaders() message.Headers {
	var none message.Headers

	return none
}

// newFields returns the parts of an HTTP request to the endpoint URL of server.
func newFields(
	t *testing.T, server string, sent message.Request,
) message.RequestFields {
	t.Helper()

	return message.RequestFields{
		Endpoint: need[types.URL](t)(types.NewURL(server + endpointPath)),
		Token: need[ocpi230http.CredentialsToken](t)(
			ocpi230http.NewCredentialsToken("example-token"),
		),
		Headers: newHeaders(t),
		Request: sent,
	}
}

// send sends the request to a server that reads it, and returns what
// the server read.
//
//nolint:ireturn // The request decides the type.
func send(
	t *testing.T, sent message.Request,
) message.Request {
	t.Helper()

	var got message.Request

	want := newFields(t, "https://www.server.com", sent)

	server := httptest.NewServer(http.StripPrefix(
		endpointPath, http.HandlerFunc(
			func(_ http.ResponseWriter, received *http.Request) {
				var err error

				got, err = readRequest(received)
				if err != nil {
					t.Error(err)
				}

				checkReceivedHeaders(t, received.Header, want)
			},
		),
	))
	defer server.Close()

	created := need[*http.Request](t)(message.NewRequest(
		t.Context(), newFields(t, server.URL, sent),
	))

	response, err := server.Client().Do(created)
	if err != nil {
		t.Fatal(err)
	}

	err = response.Body.Close()
	if err != nil {
		t.Error(err)
	}

	return got
}

// checkReceivedHeaders checks that header holds the headers in want.
func checkReceivedHeaders(
	t *testing.T, header http.Header, want message.RequestFields,
) {
	t.Helper()

	token, err := ocpi230http.ParseAuthorization(header)
	if err != nil || !token.Equal(want.Token) {
		t.Errorf("got the token %v, %v", token, err)
	}

	headers, err := message.ParseHeaders(header)
	if err != nil || !reflect.DeepEqual(headers, want.Headers) {
		t.Errorf("got the headers %v, %v", headers, err)
	}

	wantType := ""
	if want.Request.Body() != nil {
		wantType = jsonType
	}

	if got := header.Get(contentType); got != wantType {
		t.Errorf("got the Content-Type %q, want %q", got, wantType)
	}
}

func TestRequest_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	for _, sent := range []call{
		{
			method: http.MethodGet, path: rootPath,
			query: url.Values{"limit": {"10"}, "offset": {"20"}}, body: nil,
		},
		{
			method: http.MethodDelete, path: hardPath, query: url.Values{},
			body: nil,
		},
		{
			method: http.MethodPatch, path: hardPath,
			query: url.Values{"type": {"RFID"}}, body: []byte(jsonBody),
		},
	} {
		got := send(t, sent)
		if !reflect.DeepEqual(got, message.Request(sent)) {
			t.Errorf(wantFormat, got, sent)
		}
	}
}

// checkFields checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFields(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

func TestNewRequest_NeedsATokenAndTheIDs(t *testing.T) {
	t.Parallel()

	fields := newFields(t, "https://www.server.com", call{
		method: http.MethodGet, path: "", query: nil, body: nil,
	})
	fields.Token = ocpi230http.CredentialsToken{}
	fields.Headers = noHeaders()
	fields.Endpoint = types.URL{}

	got, err := message.NewRequest(t.Context(), fields)
	if got != nil {
		t.Errorf("got %v, want no request", got)
	}

	checkFields(
		t, err, types.ErrEmptyValue,
		"Authorization", "X-Request-ID", "X-Correlation-ID", "endpoint",
	)

	fields = newFields(t, server, call{
		method: http.MethodGet, path: "", query: nil, body: nil,
	})
	fields.Headers.Routing = ocpi230http.Routing{
		To: &ocpi230http.Party{}, From: &ocpi230http.Party{},
	}
	_, err = message.NewRequest(t.Context(), fields)
	checkFields(t, err, types.ErrEmptyValue, "OCPI-to", "OCPI-from")

	fields.Request = nil
	_, err = message.NewRequest(t.Context(), fields)
	checkFields(t, err, types.ErrEmptyValue, "request")
}

func TestNewRequest_RefusesAMethodThatIsNotValid(t *testing.T) {
	t.Parallel()

	got, err := message.NewRequest(t.Context(), newFields(t, server, call{
		method: "GE T", path: "", query: nil, body: nil,
	}))
	if got != nil || err == nil {
		t.Errorf("got %v, %v", got, err)
	}
}

// newReceived returns a request that a server received.
func newReceived(
	t *testing.T, method, target string, body io.Reader,
) *http.Request {
	t.Helper()

	received := httptest.NewRequestWithContext(
		t.Context(), method, target, body,
	)
	received.Header.Set(contentType, jsonType)

	return received
}

func TestReadRequest_RefusesAQueryThatIsNotValid(t *testing.T) {
	t.Parallel()

	for _, query := range []string{
		"date_from=%zz", "limit=10;offset=20", "limit=5&date_from=%zz",
	} {
		received := newReceived(t, http.MethodGet, rootPath, nil)
		received.URL.RawQuery = query

		got, err := readRequest(received)
		if got != nil {
			t.Errorf("%q: got %v, want no request", query, got)
		}

		checkFields(t, err, types.ErrInvalidValue, queryField)
	}
}

func TestReadRequest_ReportsEachFault(t *testing.T) {
	t.Parallel()

	received := newReceived(
		t, http.MethodPut, "/wrong", strings.NewReader(jsonBody),
	)
	received.URL.RawQuery = "type=%zz"
	received.Header.Set(contentType, "text/plain")

	got, err := readRequest(received)
	if got != nil {
		t.Errorf("got %v, want no request", got)
	}

	checkFields(
		t, err, types.ErrInvalidValue, queryField, pathField, contentType,
	)
}

func TestReadRequest_ReportsAnUnknownRequestAlone(t *testing.T) {
	t.Parallel()

	for target, want := range map[string]error{
		"/unknown": ocpi230http.ErrUnknownRequest,
		"/method":  ocpi230http.ErrMethodNotAllowed,
	} {
		received := newReceived(
			t, http.MethodPost, target, strings.NewReader(jsonBody),
		)
		received.URL.RawQuery = "type=%zz"
		received.Header.Del(contentType)

		_, err := readRequest(received)
		if !errors.Is(err, want) || types.ValidationErrors(err) != nil {
			t.Errorf("got %v, want only %v", err, want)
		}
	}
}

func TestReadRequest_NeedsJSONAsTheContentType(t *testing.T) {
	t.Parallel()

	for mediaType, want := range map[string]error{
		jsonType:                    nil,
		"Application/JSON":          nil,
		jsonType + "; charset=utf8": nil,
		"":                          types.ErrEmptyValue,
		"text/plain":                types.ErrInvalidValue,
		"application/json; =":       types.ErrInvalidValue,
	} {
		received := newReceived(
			t, http.MethodPatch, hardPath, strings.NewReader(jsonBody),
		)
		received.Header.Set(contentType, mediaType)

		got, err := readRequest(received)
		if want != nil {
			checkFields(t, err, want, contentType)
		}

		if (got == nil) != (want != nil) || (err == nil) != (want == nil) {
			t.Errorf("%q: got %v, %v", mediaType, got, err)
		}
	}
}

func TestReadRequest_WithoutABodyNeedsNoContentType(t *testing.T) {
	t.Parallel()

	for method, body := range map[string]string{
		http.MethodPost: "",
		// The body of a GET and of a DELETE is ignored.
		http.MethodGet:    jsonBody,
		http.MethodDelete: jsonBody,
	} {
		received := newReceived(t, method, rootPath, strings.NewReader(body))
		received.Header.Del(contentType)

		got, err := readRequest(received)
		if err != nil || len(got.Body()) != noItems {
			t.Errorf("%s: got %v, %v", method, got, err)
		}
	}
}

func TestReadRequest_AcceptsANilBody(t *testing.T) {
	t.Parallel()

	received := newReceived(t, http.MethodPost, rootPath, nil)
	received.Body = nil

	got, err := readRequest(received)
	if err != nil || got.Body() != nil {
		t.Errorf("got %v, %v, want a request without a body", got, err)
	}
}

func TestReadRequest_ReportsABodyThatIsTooLarge(t *testing.T) {
	t.Parallel()

	const limit = 10

	received := newReceived(
		t, http.MethodPut, hardPath, strings.NewReader(jsonBody),
	)
	received.Body = http.MaxBytesReader(
		httptest.NewRecorder(), received.Body, limit,
	)

	got, err := readRequest(received)

	tooLarge, found := errors.AsType[*http.MaxBytesError](err)
	if got != nil || !found || tooLarge.Limit != limit {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestReadRequest_ReadsOnlyTheBodyOfABodyMethod(t *testing.T) {
	t.Parallel()

	body := strings.NewReader(jsonBody)
	received := newReceived(t, http.MethodPost, rootPath, body)

	got, err := message.ReadRequest(received, parse, http.MethodPut)
	if err != nil || got.Body() != nil || body.Len() != len(jsonBody) {
		t.Errorf("got %v, %v, with %d bytes left", got, err, body.Len())
	}
}

func TestHeaders_Reply(t *testing.T) {
	t.Parallel()

	sent := newHeaders(t)
	got := sent.Reply()

	if got.IDs != sent.IDs || got.Routing.To != sent.Routing.From ||
		got.Routing.From != sent.Routing.To {
		t.Errorf("got %v for %v", got, sent)
	}
}

func TestParseHeaders_ReportsEachHeader(t *testing.T) {
	t.Parallel()

	got, err := message.ParseHeaders(http.Header{
		"Ocpi-To-Party-Id": {"TNM"},
	})
	if !reflect.DeepEqual(got, noHeaders()) {
		t.Errorf("got %v, want no headers", got)
	}

	checkFields(
		t, err, types.ErrEmptyValue,
		"X-Request-ID", "X-Correlation-ID", "OCPI-to-country-code",
	)
}
