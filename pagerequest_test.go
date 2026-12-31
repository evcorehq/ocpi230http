//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"net/url"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	dateFrom = "2016-01-01T00:00:00Z"
	dateTo   = "2016-12-31T23:59:59Z"
	// allParameters is a query with each parameter, sorted by name.
	allParameters = "date_from=2016-01-01T00%3A00%3A00Z&" +
		"date_to=2016-12-31T23%3A59%3A59Z&limit=50&offset=150"
	limitName  = "limit"
	offsetName = "offset"
	pageLimit  = 50
	pageOffset = 150
)

// queryOf returns the parameters in text.
func queryOf(t *testing.T, text string) url.Values {
	t.Helper()

	query, err := url.ParseQuery(text)
	if err != nil {
		t.Fatal(err)
	}

	return query
}

func TestParsePageRequest_ReadsEachParameter(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParsePageRequest(
		queryOf(t, allParameters+"&other=1"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.DateFrom().String() != dateFrom || got.DateTo().String() != dateTo ||
		got.Offset() != pageOffset || *got.Limit() != pageLimit {
		t.Errorf("got %v", got)
	}

	query := queryOf(t, "limit=1&other=1")
	got.Write(query)

	const want = allParameters + "&other=1"
	if query.Encode() != want {
		t.Errorf("got %s, want %s", query.Encode(), want)
	}
}

func TestParsePageRequest_EachParameterIsOptional(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParsePageRequest(url.Values{})
	if err != nil || got != (ocpi230http.PageRequest{}) {
		t.Errorf("got %v, %v", got, err)
	}

	query := queryOf(t, allParameters)
	got.Write(query)

	if query.Encode() != "" {
		t.Errorf("got %s, want no parameter", query.Encode())
	}

	// request.URL needs the names, to refuse an endpoint URL that has one.
	for name, values := range queryOf(t, allParameters) {
		got, found := query[name]
		if !found || len(got) == len(values) {
			t.Errorf("%s: got %v, %v, want the name alone", name, got, found)
		}
	}
}

func TestParsePageRequest_ReportsEachBadParameter(t *testing.T) {
	t.Parallel()

	for query, want := range map[string][]string{
		"offset=-1&limit=1.5":                 {offsetName, limitName},
		"offset=%2B1":                         {offsetName},
		"limit=99999999999999999999":          {limitName},
		"limit=1&limit=1":                     {limitName},
		"limit=&limit=":                       {limitName},
		"date_from=2016-01-01&date_to=today":  {"date_from", "date_to"},
		"date_to=2016-01-01T00:00:00%2B00:00": {"date_to"},
	} {
		got, err := ocpi230http.ParsePageRequest(queryOf(t, query))
		if !errors.Is(err, types.ErrInvalidValue) ||
			!slices.Equal(fieldsOf(err), want) ||
			got != (ocpi230http.PageRequest{}) {
			t.Errorf("%s: got %v, %v", query, got, err)
		}
	}

	_, err := ocpi230http.ParsePageRequest(queryOf(t, "limit=&date_from="))
	if !errors.Is(err, types.ErrEmptyValue) ||
		!slices.Equal(fieldsOf(err), []string{"date_from", limitName}) {
		t.Errorf("no value: got %v", err)
	}
}

func TestNewPageRequest_RefusesNegativeNumbers(t *testing.T) {
	t.Parallel()

	const negative = -1

	limit := negative

	_, err := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: negative, Limit: &limit,
	})
	if !errors.Is(err, types.ErrInvalidValue) ||
		!slices.Equal(fieldsOf(err), []string{offsetName, limitName}) {
		t.Errorf("got %v", err)
	}
}

func TestNewPageRequest_KeepsItsOwnCopy(t *testing.T) {
	t.Parallel()

	limit := pageLimit

	page, err := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: pageOffset, Limit: &limit,
	})
	if err != nil {
		t.Fatal(err)
	}

	limit++
	*page.Limit() = limit

	if *page.Limit() != pageLimit {
		t.Errorf("got the limit %d, want %d", *page.Limit(), pageLimit)
	}
}

// TestPageRequest_NextURL uses the examples of the spec. The filter keeps its
// plus sign and its colons.
func TestPageRequest_NextURL(t *testing.T) {
	t.Parallel()

	const (
		base     = "https://www.server.com/ocpi/cpo/2.2.1/cdrs/"
		maxLimit = 100
		// secondPage follows a first page of maxLimit objects.
		secondPage = "?limit=100&offset=100"
	)

	for query, want := range map[string]string{
		"?offset=50&limit=100": "?limit=100&offset=150",
		"?limit=2000":          secondPage,
		"?limit=10":            "?limit=10&offset=10",
		"?limit=0":             secondPage,
		"":                     secondPage,
		"?date_from=" + dateFrom + "&name=a%2Bb": "?date_from=" +
			"2016-01-01T00%3A00%3A00Z&limit=100&name=a%2Bb&offset=100",
	} {
		current, err := url.Parse(base + query)
		if err != nil {
			t.Fatal(err)
		}

		page, err := ocpi230http.ParsePageRequest(current.Query())
		got := page.NextURL(current, maxLimit).String()

		if err != nil || got != base+want || current.String() != base+query {
			t.Errorf("%s: got %s, %v, want %s", query, got, err, want)
		}
	}
}

func FuzzParsePageRequest(f *testing.F) {
	for _, seed := range []string{
		allParameters, "", limitName, "limit=0", "offset=-1", "date_to=a",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		// The parameters that can be read count, as in http.Request.
		query, _ := url.ParseQuery(text)
		got, err := ocpi230http.ParsePageRequest(query)

		written := url.Values{}
		got.Write(written)

		again, againErr := ocpi230http.ParsePageRequest(written)
		rewritten := url.Values{}
		again.Write(rewritten)

		if againErr != nil || written.Encode() != rewritten.Encode() {
			t.Errorf("%q: %v, %v became %v", text, written, err, rewritten)
		}
	})
}
