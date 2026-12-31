//go:build !unit && !integration

package message_test

import (
	"bytes"
	"net/http"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi230http/message"
	types "github.com/evcorehq/ocpi230types"
)

// checkSame checks that again, the result of a second reading, is the same as
// got.
func checkSame(t *testing.T, again any, err error, got any) {
	t.Helper()

	if err != nil || !reflect.DeepEqual(again, got) {
		t.Errorf("got %v, %v, want %v", again, err, got)
	}
}

// headerOf returns a header with each value that is not empty.
func headerOf(values map[string]string) http.Header {
	header := http.Header{}

	for name, value := range values {
		if value != "" {
			header.Set(name, value)
		}
	}

	return header
}

// FuzzParseHeaders checks that headers that ParseHeaders accepts are the same
// after they are sent again.
func FuzzParseHeaders(f *testing.F) {
	f.Add(requestId, correlationId, "NL", "TNM")
	f.Add(requestId, correlationId, "", "")
	f.Add(requestId, correlationId, "NL", "")
	f.Add("", "", "NLD", "é")

	f.Fuzz(func(
		t *testing.T, request, correlation, countryCode, partyId string,
	) {
		got, err := message.ParseHeaders(headerOf(map[string]string{
			"X-Request-ID": request, "X-Correlation-ID": correlation,
			"OCPI-to-country-code": countryCode, "OCPI-to-party-id": partyId,
		}))
		if err != nil {
			checkNoHeaders(t, got, err)

			return
		}

		fields := newFields(t, server, call{
			method: http.MethodGet, path: "", query: nil, body: nil,
		})
		fields.Headers = got

		again, err := message.ParseHeaders(need[*http.Request](t)(
			message.NewRequest(t.Context(), fields),
		).Header)
		checkSame(t, again, err, got)
	})
}

// checkNoHeaders checks that refused headers were never set, and that err holds
// a fault.
func checkNoHeaders(t *testing.T, got message.Headers, err error) {
	t.Helper()

	if !reflect.DeepEqual(got, noHeaders()) ||
		types.ValidationErrors(err) == nil {
		t.Errorf("got %v, %v, want no headers", got, err)
	}
}

// FuzzReadRequest checks that a request that ReadRequest accepts is the same
// after it is sent again.
func FuzzReadRequest(f *testing.F) {
	f.Add("limit=10&offset=20", jsonType, []byte(jsonBody))
	f.Add("date_from=%zz", "Application/JSON; charset=utf8", []byte("{}"))
	f.Add("limit=10;offset=20", "text/plain", []byte("{"))
	f.Add("", "", []byte(nil))

	f.Fuzz(func(t *testing.T, query, mediaType string, body []byte) {
		received := newReceived(
			t, http.MethodPost, rootPath, bytes.NewReader(body),
		)
		received.URL.RawQuery = query
		received.Header.Set(contentType, mediaType)

		got, err := message.ReadRequest(received, parse)
		if err != nil {
			if got != nil || types.ValidationErrors(err) == nil {
				t.Errorf("got %v, %v, want no request", got, err)
			}

			return
		}

		sent := need[*http.Request](t)(message.NewRequest(
			t.Context(), newFields(t, server, got),
		))
		again := newReceived(t, sent.Method, rootPath, sent.Body)
		again.URL.RawQuery = sent.URL.RawQuery

		repeated, err := message.ReadRequest(again, parse)
		checkSame(t, repeated, err, got)
	})
}
