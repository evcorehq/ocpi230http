//go:build !unit && !integration

package message_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	types "github.com/evcorehq/ocpi230types"
)

const (
	wantNoResponse   = "got %v, want no response"
	totalCount       = 2
	pageLimit        = 50
	firstItem        = 0
	totalCountHeader = "X-Total-Count"
	limitHeader      = "X-Limit"
	belowZero        = -1
	tooHigh          = 600
	resultFormat     = "got %v, %v, want %v"
	secondURL        = "https://www.server.com/ocpi/2.3.0/tokens?offset=50"
	locationHeader   = "Location"
	cdrURL           = "https://www.server.com/cdrs/1234"
	tokenJSON        = `{"country_code":"NL","party_id":"TNM",` +
		`"uid":"012345678","type":"RFID","contract_id":"NL8ACC12E46L89",` +
		`"issuer":"TheNewMotion","valid":true,"whitelist":"ALWAYS",` +
		`"last_updated":"2015-06-29T22:39:09Z"}`
	emptyResponse = `{"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}`
)

// readToken returns a Token.
func readToken(t *testing.T) types.Token {
	t.Helper()

	return need[ocpi230http.Decoded[types.Token]](t)(
		ocpi230http.Decode[types.Token]([]byte(tokenJSON)),
	).Value
}

// newTime returns the time of a response.
func newTime(t *testing.T) types.DateTime {
	t.Helper()

	return need[types.DateTime](t)(types.NewDateTime("2019-06-24T13:00:00Z"))
}

// newList returns the response with a page of tokens.
func newList(t *testing.T, tokens ...types.Token) message.Response {
	t.Helper()

	total, limit := totalCount, pageLimit

	return need[message.Response](t)(message.NewListResponse(
		message.ListResponseFields[types.Token]{
			Headers: newHeaders(t).Reply(),
			Page: ocpi230http.PageResponse{
				Next:       need[*url.URL](t)(url.Parse(secondURL)),
				TotalCount: &total, Limit: &limit,
			},
			Objects: tokens, Timestamp: newTime(t),
		},
	))
}

// write returns the HTTP response that a client gets.
func write(t *testing.T, sent message.Response) *http.Response {
	t.Helper()

	recorder := httptest.NewRecorder()

	err := sent.Write(recorder)
	if err != nil {
		t.Fatal(err)
	}

	return recorder.Result()
}

// arrive returns the response after it is written and read again.
func arrive(t *testing.T, sent message.Response) message.Response {
	t.Helper()

	received := write(t, sent)
	defer func() { _ = received.Body.Close() }()

	got := need[message.Response](t)(
		message.ReadResponse(received, newHeaders(t)),
	)
	if !reflect.DeepEqual(got, sent) {
		t.Errorf(wantFormat, got, sent)
	}

	return got
}

func TestListResponse_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	token := readToken(t)

	got, err := message.ListIn[types.Token](arrive(t, newList(t, token)))
	if err != nil || len(got) == noItems ||
		!reflect.DeepEqual(got[firstItem].Value, token) {
		t.Errorf(resultFormat, got, err, token)
	}

	empty := newList(t)
	if string(empty.Body.Data) != "[]" {
		t.Errorf("got the data %s for an empty page", empty.Body.Data)
	}

	got, err = message.ListIn[types.Token](arrive(t, empty))
	if err != nil || len(got) != noItems {
		t.Errorf("got %v, %v, want an empty list", got, err)
	}
}

func TestNewListResponse_NeedsTheCounts(t *testing.T) {
	t.Parallel()

	var none types.Token

	got, err := message.NewListResponse(message.ListResponseFields[types.Token]{
		Headers: newHeaders(t).Reply(),
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Objects: nil, Timestamp: newTime(t),
	})
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(t, err, types.ErrEmptyValue, totalCountHeader, limitHeader)

	_, err = message.NewObjectResponse(
		message.ObjectResponseFields[types.Token]{
			Headers: newHeaders(t), Object: none, Timestamp: newTime(t),
		},
	)
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v for a Token that was never set", err)
	}
}

// noResponse returns the zero value, which every error comes with.
func noResponse() message.Response {
	var none message.Response

	return none
}

func TestObjectResponse_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	token := readToken(t)
	sent := need[message.Response](t)(message.NewObjectResponse(
		message.ObjectResponseFields[types.Token]{
			Headers: newHeaders(t).Reply(), Object: token,
			Timestamp: newTime(t),
		},
	))

	got, err := message.ObjectIn[types.Token](arrive(t, sent))
	if err != nil || !reflect.DeepEqual(got.Value, token) {
		t.Errorf(resultFormat, got.Value, err, token)
	}
}

func TestResponse_HasALocation(t *testing.T) {
	t.Parallel()

	location := need[types.URL](t)(types.NewURL(cdrURL))
	sent := newAnswer(t, http.StatusCreated, ocpi230http.StatusCodeSuccess)
	sent.Location = &location

	arrive(t, sent)

	received := write(t, sent)
	defer func() { _ = received.Body.Close() }()

	if got := received.Header.Get(locationHeader); got != cdrURL {
		t.Errorf("got the Location %q, want %q", got, cdrURL)
	}

	received.Header.Set(locationHeader, "/cdrs/1234")

	_, err := message.ReadResponse(received, newHeaders(t))
	checkFields(t, err, types.ErrInvalidValue, locationHeader)

	sent.Location = &types.URL{}
	recorder := httptest.NewRecorder()
	checkFields(t, sent.Write(recorder), types.ErrEmptyValue, locationHeader)
}

func TestResponse_WriteRemovesAnOldLocation(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	recorder.Header().Set(locationHeader, cdrURL)

	err := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess).
		Write(recorder)
	if err != nil || recorder.Header().Get(locationHeader) != "" {
		t.Errorf("got %v, %v", recorder.Header(), err)
	}
}

// brokenWriter is a connection that cannot be written.
type brokenWriter struct{ http.ResponseWriter }

func (brokenWriter) Write([]byte) (int, error) { return noItems, errReader }

func TestResponse_WriteReportsAConnectionWithAFault(t *testing.T) {
	t.Parallel()

	err := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess).
		Write(brokenWriter{ResponseWriter: httptest.NewRecorder()})
	if !errors.Is(err, errReader) {
		t.Errorf(wantFormat, err, errReader)
	}
}

// newAnswer returns a response without data.
func newAnswer(
	t *testing.T, status int, code ocpi230http.StatusCode,
) message.Response {
	t.Helper()

	return message.Response{
		HTTPStatus: status, Headers: newHeaders(t).Reply(),
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Location: nil,
		Body: ocpi230http.Response{
			Data: nil, StatusCode: code, StatusMessage: nil,
			Timestamp: newTime(t), Unknown: nil,
		},
	}
}

// checkNoSuccess checks that err wraps ErrNoSuccess.
func checkNoSuccess(t *testing.T, err error) {
	t.Helper()

	if !errors.Is(err, message.ErrNoSuccess) {
		t.Errorf(wantFormat, err, message.ErrNoSuccess)
	}
}

func TestResponse_HasNoObjectsWithoutSuccess(t *testing.T) {
	t.Parallel()

	for _, sent := range []message.Response{
		newAnswer(t, http.StatusOK, ocpi230http.StatusCodeInvalidParameters),
		newAnswer(t, http.StatusNotFound, ocpi230http.StatusCodeSuccess),
	} {
		got := arrive(t, sent)

		tokens, err := message.ListIn[types.Token](got)
		if tokens != nil || !errors.Is(err, message.ErrNoSuccess) {
			t.Errorf("got %v, %v", tokens, err)
		}

		_, err = message.ObjectIn[types.Token](got)
		checkNoSuccess(t, err)
		checkNoSuccess(t, got.CheckSuccess())
	}
}

func TestResponse_WithoutData(t *testing.T) {
	t.Parallel()

	got := arrive(t, newAnswer(
		t, http.StatusCreated, ocpi230http.StatusCodeSuccess,
	))

	err := got.CheckSuccess()
	if err != nil {
		t.Errorf("got %v, want success", err)
	}

	tokens, err := message.ListIn[types.Token](got)
	if err != nil || len(tokens) != noItems {
		t.Errorf("got %v, %v, want an empty list", tokens, err)
	}

	_, err = message.ObjectIn[types.Token](got)
	checkFields(t, err, types.ErrEmptyValue, "data")
}

func TestResponse_RefusesANegativeCount(t *testing.T) {
	t.Parallel()

	negative := belowZero
	page := ocpi230http.PageResponse{
		Next: nil, TotalCount: &negative, Limit: &negative,
	}

	got, err := message.NewListResponse(message.ListResponseFields[types.Token]{
		Headers: newHeaders(t).Reply(), Page: page, Objects: nil,
		Timestamp: newTime(t),
	})
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(t, err, types.ErrInvalidValue, totalCountHeader, limitHeader)

	sent := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess)
	sent.Page = page
	recorder := httptest.NewRecorder()

	checkFields(
		t, sent.Write(recorder), types.ErrInvalidValue, totalCountHeader,
		limitHeader,
	)

	if len(recorder.Header()) != noItems || recorder.Body.Len() != noItems {
		t.Errorf("got %v, %s", recorder.Header(), recorder.Body)
	}
}

func TestResponse_WriteRefusesAndWritesNothing(t *testing.T) {
	t.Parallel()

	for _, status := range []int{
		noItems, http.StatusContinue, tooHigh, http.StatusNoContent,
		http.StatusResetContent, http.StatusNotModified,
	} {
		recorder := httptest.NewRecorder()

		err := newAnswer(t, status, ocpi230http.StatusCodeSuccess).
			Write(recorder)
		checkFields(t, err, types.ErrInvalidValue, "HTTP status code")

		if len(recorder.Header()) != noItems || recorder.Body.Len() != noItems {
			t.Errorf("got %v, %s", recorder.Header(), recorder.Body)
		}
	}

	sent := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess)
	sent.Headers = noHeaders()

	checkFields(
		t, sent.Write(httptest.NewRecorder()), types.ErrEmptyValue,
		requestIdName, "X-Correlation-ID",
	)

	recorder := httptest.NewRecorder()
	sent.Headers = newHeaders(t)
	sent.Headers.Routing.From = &ocpi230http.Party{}

	checkFields(t, sent.Write(recorder), types.ErrEmptyValue, "OCPI-from")

	if len(recorder.Header()) != noItems {
		t.Errorf("got %v, want no headers", recorder.Header())
	}
}

// newReply returns an HTTP response with body and the headers of a reply.
func newReply(t *testing.T, body io.Reader) *http.Response {
	t.Helper()

	received := write(t, newAnswer(
		t, http.StatusOK, ocpi230http.StatusCodeSuccess,
	))
	received.Body = io.NopCloser(body)

	return received
}

func TestReadResponse_ChecksTheHeaders(t *testing.T) {
	t.Parallel()

	received := newReply(t, strings.NewReader(emptyResponse))
	defer func() { _ = received.Body.Close() }()

	received.Header.Set(requestIdName, "request-2")
	received.Header.Set(limitHeader, "many")
	received.Header.Set(contentType, "text/html")

	got, err := message.ReadResponse(received, newHeaders(t))
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(
		t, err, types.ErrInvalidValue, requestIdName, limitHeader, contentType,
	)
}

// errReader is the fault of a connection that ends too early.
var errReader = errors.New("the connection is closed")

// brokenReader is a body that cannot be read.
type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return noItems, errReader }

func TestReadResponse_ReportsANilBody(t *testing.T) {
	t.Parallel()

	var received http.Response

	_, err := message.ReadResponse(&received, newHeaders(t))
	if !errors.Is(err, ocpi230http.ErrInvalidJSON) {
		t.Errorf("got %v, want %v", err, ocpi230http.ErrInvalidJSON)
	}
}

func TestReadResponse_ReportsABodyWithAFault(t *testing.T) {
	t.Parallel()

	for body, want := range map[io.Reader]error{
		strings.NewReader("<html>"): ocpi230http.ErrInvalidJSON,
		strings.NewReader("{}"):     types.ErrEmptyValue,
		brokenReader{}:              errReader,
	} {
		received := newReply(t, body)

		got, err := message.ReadResponse(received, newHeaders(t))
		if !errors.Is(err, want) || !reflect.DeepEqual(got, noResponse()) {
			t.Errorf(resultFormat, got, err, want)
		}

		_ = received.Body.Close()
	}
}

// FuzzReadResponse checks that a body that ReadResponse accepts is the same
// after it is written again.
func FuzzReadResponse(f *testing.F) {
	for _, seed := range []string{
		emptyResponse, "{}", "[]", "<html>",
		`{"data":[{}],"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}`,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, body string) {
		received := newReply(t, strings.NewReader(body))
		defer func() { _ = received.Body.Close() }()

		got, err := message.ReadResponse(received, newHeaders(t))
		if err == nil {
			// Write leaves out the fields that the spec does not name.
			got.Body.Unknown = nil
			arrive(t, got)

			return
		}

		if !reflect.DeepEqual(got, noResponse()) {
			t.Errorf("got %v with %v", got, err)
		}
	})
}
