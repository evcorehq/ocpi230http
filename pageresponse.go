package ocpi230http

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

const (
	linkHeader          = "Link"
	totalCountHeader    = "X-Total-Count"
	pageLimitHeader     = "X-Limit"
	pageResponseSection = "Transport and format, Paginated Response"
)

// PageResponse holds the headers of a response with a page of a list. A server
// sets TotalCount and Limit in each one, and Next on every page but the last.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Response.
type PageResponse struct {
	// Next is the link to the next page, in the Link header. It is nil on the
	// last page.
	//
	// It comes from the other platform. Before you send a credentials token to
	// it, check that its host is the one of the endpoint. A relative link
	// needs [url.URL.ResolveReference] with the URL of the request.
	Next *url.URL
	// TotalCount is X-Total-Count: "The total number of objects available in
	// the server system that match the given query".
	TotalCount *int
	// Limit is X-Limit: "The maximum number of objects that the server can
	// return."
	Limit *int
}

// ParsePageResponse returns the headers of a response with a page.
//
// The spec requires X-Total-Count and X-Limit. If one is missing, its field is
// nil and there is no error, because a client can still follow the link.
//
// It returns an error that joins one [*types.ValidationError] for each header
// that wraps:
//   - [types.ErrEmptyValue] if X-Total-Count or X-Limit is empty.
//   - [types.ErrInvalidValue] if one of them is present twice, or is not a
//     whole number of 0 or more, or if the Link header is not a list of links
//     (RFC 8288, section 3).
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Response.
func ParsePageResponse(header http.Header) (PageResponse, error) {
	next, linkErr := parseNextLink(header.Values(linkHeader))
	totalCount, totalErr := parseCountHeader(header, totalCountHeader)
	limit, limitErr := parseCountHeader(header, pageLimitHeader)

	err := errors.Join(linkErr, totalErr, limitErr)
	if err != nil {
		return PageResponse{}, err
	}

	return PageResponse{Next: next, TotalCount: totalCount, Limit: limit}, nil
}

// parseCountHeader returns the number in the header name, or nil if the header
// is missing.
func parseCountHeader(header http.Header, name string) (*int, error) {
	if len(header.Values(name)) == noValues {
		return nil, nil //nolint:nilnil // A missing header is no error.
	}

	value, err := singleHeader(header, name, intType, pageResponseSection)
	if err != nil {
		return nil, err
	}

	count, err := parseCount(name, value, pageResponseSection)
	if err != nil {
		return nil, err
	}

	return &count, nil
}

// Write sets the three headers. It removes the header of a field that is nil.
func (p PageResponse) Write(header http.Header) {
	header.Del(linkHeader)

	if p.Next != nil {
		header.Set(linkHeader, "<"+p.Next.String()+`>; rel="next"`)
	}

	writeCount(header, totalCountHeader, p.TotalCount)
	writeCount(header, pageLimitHeader, p.Limit)
}

// writeCount sets the header name to count, or removes it if count is nil.
func writeCount(header http.Header, name string, count *int) {
	if count == nil {
		header.Del(name)

		return
	}

	header.Set(name, strconv.Itoa(*count))
}
