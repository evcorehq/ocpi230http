//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	requestIdHeader     = "X-Request-ID"
	correlationIdHeader = "X-Correlation-ID"
	requestId           = "request-1"
	correlationId       = "correlation-1"
)

// headerOf returns a header with one value for each name in pairs.
func headerOf(pairs map[string]string) http.Header {
	header := http.Header{}
	for name, value := range pairs {
		header.Set(name, value)
	}

	return header
}

// fieldsOf returns the field of each *ValidationError in err, in order.
func fieldsOf(err error) []string {
	found := types.ValidationErrors(err)
	fields := make([]string, len(found))

	for i, validation := range found {
		fields[i] = validation.Field
	}

	return fields
}

func TestParseMessageIDs_ReadsWhatWriteWrites(t *testing.T) {
	t.Parallel()

	ids, err := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: requestId, CorrelationId: correlationId,
	})
	if err != nil {
		t.Fatal(err)
	}

	header := headerOf(map[string]string{requestIdHeader: "old"})
	ids.Write(header)

	got, err := ocpi230http.ParseMessageIDs(header)
	if err != nil || got != ids || got.RequestId() != requestId ||
		got.CorrelationId() != correlationId {
		t.Errorf("got %v, %v, want %v", got, err, ids)
	}
}

func TestParseMessageIDs_ReportsEachMissingHeader(t *testing.T) {
	t.Parallel()

	both := []string{requestIdHeader, correlationIdHeader}

	_, err := ocpi230http.ParseMessageIDs(http.Header{})
	if !errors.Is(err, types.ErrEmptyValue) ||
		!slices.Equal(fieldsOf(err), both) {
		t.Errorf("no header: got %v", err)
	}

	_, err = ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: "", CorrelationId: "",
	})
	if !slices.Equal(fieldsOf(err), both) {
		t.Errorf("no field: got %v", err)
	}

	got, err := ocpi230http.ParseMessageIDs(
		headerOf(map[string]string{requestIdHeader: requestId}),
	)
	if !slices.Equal(fieldsOf(err), []string{correlationIdHeader}) ||
		got != (ocpi230http.MessageIDs{}) {
		t.Errorf("one header: got %v, %v", got, err)
	}
}

func TestParseMessageIDs_RefusesTwoValues(t *testing.T) {
	t.Parallel()

	header := headerOf(map[string]string{
		requestIdHeader: requestId, correlationIdHeader: correlationId,
	})
	header.Add(requestIdHeader, requestId)

	empty := headerOf(map[string]string{
		requestIdHeader: "", correlationIdHeader: correlationId,
	})
	empty.Add(requestIdHeader, "")

	for _, twice := range []http.Header{header, empty} {
		_, err := ocpi230http.ParseMessageIDs(twice)
		if !errors.Is(err, types.ErrInvalidValue) ||
			!slices.Equal(fieldsOf(err), []string{requestIdHeader}) {
			t.Errorf("%v: got %v, want ErrInvalidValue", twice, err)
		}
	}
}

func FuzzParseMessageIDs(f *testing.F) {
	f.Add(requestId, correlationId)
	f.Add("", correlationId)

	f.Fuzz(func(t *testing.T, request, correlation string) {
		got, err := ocpi230http.ParseMessageIDs(headerOf(map[string]string{
			requestIdHeader: request, correlationIdHeader: correlation,
		}))

		header := http.Header{}
		got.Write(header)

		again, againErr := ocpi230http.ParseMessageIDs(header)
		if again != got || (againErr == nil) != (err == nil) {
			t.Errorf("%v, %v became %v, %v", got, err, again, againErr)
		}
	})
}
