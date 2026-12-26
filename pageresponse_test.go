//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	linkHeader       = "Link"
	totalCountHeader = "X-Total-Count"
	pageLimitHeader  = "X-Limit"
	nextPage         = "https://www.server.com/ocpi/cpo/2.2.1/cdrs/" +
		"?offset=150&limit=50"
	// nextLink is the example of the spec.
	nextLink = "<" + nextPage + `>; rel="next"`
	oneText  = "1"
	lastLink = `<https://www.server.com/last>; rel="last"`
)

func TestParsePageResponse_ReadsWhatWriteWrites(t *testing.T) {
	t.Parallel()

	next, err := url.Parse(nextPage)
	if err != nil {
		t.Fatal(err)
	}

	total, limit := pageOffset, pageLimit
	header := http.Header{}
	ocpi230http.PageResponse{
		Next: next, TotalCount: &total, Limit: &limit,
	}.Write(header)

	if got := header.Get(linkHeader); got != nextLink {
		t.Errorf("got the link %s, want %s", got, nextLink)
	}

	got, err := ocpi230http.ParsePageResponse(header)
	if err != nil || got.Next.String() != nextPage ||
		*got.TotalCount != total || *got.Limit != limit {
		t.Errorf("got %v, %v", got, err)
	}
}

// TestPageResponse_WriteRemovesOldHeaders covers the last page, which has no
// link.
func TestPageResponse_WriteRemovesOldHeaders(t *testing.T) {
	t.Parallel()

	header := headerOf(map[string]string{
		linkHeader:       nextLink,
		totalCountHeader: oneText,
		pageLimitHeader:  oneText,
	})

	var empty ocpi230http.PageResponse

	empty.Write(header)

	got, err := ocpi230http.ParsePageResponse(header)
	if err != nil || got != empty || len(header) != len(http.Header{}) {
		t.Errorf("got %v, %v, from %v", got, err, header)
	}
}

func TestParsePageResponse_FindsTheNextLink(t *testing.T) {
	t.Parallel()

	const (
		comma     = "https://www.server.com/a,b;c"
		commaLink = "<" + comma + ">"
	)

	for name, test := range map[string]struct {
		links []string
		want  string
	}{
		"second link":   {[]string{lastLink + ", " + nextLink}, nextPage},
		"second header": {[]string{lastLink, nextLink}, nextPage},
		"first of two":  {[]string{nextLink + ",<b>;rel=next"}, nextPage},
		"rel is last": {
			[]string{"<" + nextPage + `>; title="a, \"b\"; c" ; rel="next"`},
			nextPage,
		},
		"no quotes":        {[]string{commaLink + ";REL = Next"}, comma},
		"two relations":    {[]string{commaLink + `; rel="last next"`}, comma},
		"empty elements":   {[]string{",," + commaLink + "; rel=next,"}, comma},
		"relative":         {[]string{`<?offset=5>; rel="next"`}, "?offset=5"},
		"another relation": {[]string{lastLink}, ""},
		"first rel counts": {[]string{lastLink + "; rel=next"}, ""},
		"no relation":      {[]string{commaLink}, ""},
		"empty":            {[]string{""}, ""},
	} {
		got, err := ocpi230http.ParsePageResponse(
			http.Header{linkHeader: test.links},
		)

		var link string
		if got.Next != nil {
			link = got.Next.String()
		}

		if err != nil || link != test.want {
			t.Errorf("%s: got %q, %v, want %q", name, link, err, test.want)
		}
	}
}

func TestParsePageResponse_RefusesBadHeaders(t *testing.T) {
	t.Parallel()

	for _, link := range []string{
		nextPage, "<https://a", `<https://a> rel="next"`,
		`<://a>; rel="next"`, lastLink + ", next",
	} {
		got, err := ocpi230http.ParsePageResponse(
			http.Header{linkHeader: {link}},
		)
		if !errors.Is(err, types.ErrInvalidValue) || got.Next != nil ||
			!slices.Equal(fieldsOf(err), []string{linkHeader}) {
			t.Errorf("%s: got %v, %v", link, got, err)
		}
	}

	header := headerOf(map[string]string{
		totalCountHeader: "many", pageLimitHeader: oneText,
	})
	header.Add(pageLimitHeader, oneText)

	_, err := ocpi230http.ParsePageResponse(header)
	if !errors.Is(err, types.ErrInvalidValue) || !slices.Equal(
		fieldsOf(err), []string{totalCountHeader, pageLimitHeader},
	) {
		t.Errorf("counts: got %v", err)
	}
}

func FuzzParsePageResponse(f *testing.F) {
	for _, seed := range []string{
		nextLink, lastLink, "", "<>;rel=next", `<a>;rel="next\`, "<a>;;,<b",
	} {
		f.Add(seed, oneText)
	}

	f.Fuzz(func(t *testing.T, link, count string) {
		got, err := ocpi230http.ParsePageResponse(http.Header{
			linkHeader: {link}, totalCountHeader: {count},
		})

		written := http.Header{}
		got.Write(written)

		again, againErr := ocpi230http.ParsePageResponse(written)
		rewritten := http.Header{}
		again.Write(rewritten)

		if againErr != nil ||
			written.Get(linkHeader) != rewritten.Get(linkHeader) ||
			(err != nil && len(written) != len(http.Header{})) {
			t.Errorf("%v, %v became %v, %v", written, err, rewritten, againErr)
		}
	})
}
