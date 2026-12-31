package ocpi230http

import (
	"errors"
	"net/url"
	"strconv"
	"strings"

	types "github.com/evcorehq/ocpi230types"
)

const (
	dateFromParameter  = "date_from"
	dateToParameter    = "date_to"
	offsetParameter    = "offset"
	limitParameter     = "limit"
	dateTimeType       = "DateTime"
	intType            = "int"
	pageRequestSection = "Transport and format, Paginated Request"
	countRule          = "the value must be a whole number, 0 or more"

	decimalBase = 10
	// countBits is the size of the largest int, without its sign.
	countBits = strconv.IntSize - 1
)

// PageRequestFields holds the fields of a [PageRequest]. Each one is optional.
type PageRequestFields struct {
	// DateFrom is date_from: "Only return objects that have last_updated
	// after or equal to this Date/Time (inclusive)."
	DateFrom *types.DateTime
	// DateTo is date_to: "Only return objects that have last_updated up to
	// this Date/Time, but not including (exclusive)."
	DateTo *types.DateTime
	// Offset is offset: "The offset of the first object returned. Default is 0
	// (the first object)."
	Offset int
	// Limit is limit: "The maximum number of objects to GET." The server can
	// return fewer.
	Limit *int
}

// PageRequest holds the query parameters of a GET request for a list.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Request.
type PageRequest struct{ fields PageRequestFields }

// NewPageRequest creates a [PageRequest]. It returns an error that joins one
// [*types.ValidationError] for each negative number, which wraps
// [types.ErrInvalidValue]. The spec does not say what a negative number means.
//
// The spec states no rule between the two dates, so there is no error when
// DateTo is before DateFrom.
func NewPageRequest(fields PageRequestFields) (PageRequest, error) {
	err := checkCount(offsetParameter, fields.Offset, pageRequestSection)

	if fields.Limit != nil {
		err = errors.Join(err, checkCount(
			limitParameter, *fields.Limit, pageRequestSection,
		))
	}

	if err != nil {
		return PageRequest{}, err
	}

	return PageRequest{fields: PageRequestFields{
		DateFrom: copyPointer(fields.DateFrom),
		DateTo:   copyPointer(fields.DateTo),
		Offset:   fields.Offset,
		Limit:    copyPointer(fields.Limit),
	}}, nil
}

// checkCount returns an error if value, the number in field, is negative.
func checkCount(field string, value int, section string) error {
	if value >= noValues {
		return nil
	}

	return refused(field, intType, strconv.Itoa(value), countRule, section)
}

// parseCount returns the number in text, the value of field.
func parseCount(field, text, section string) (int, error) {
	count, err := strconv.ParseUint(text, decimalBase, countBits)
	if err != nil {
		return noValues, refused(field, intType, text, countRule, section)
	}

	return int(count), nil
}

// ParsePageRequest returns the parameters for a page in query, the query of a
// GET request. It ignores the other parameters.
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that wraps:
//   - [types.ErrEmptyValue] if the parameter has no value, as in "?limit=".
//   - [types.ErrInvalidValue] if it is present twice, if a date is not a
//     DateTime, or if a number is negative or not a whole number.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Request.
func ParsePageRequest(query url.Values) (PageRequest, error) {
	dateFrom, fromErr := parseParameter(
		query, dateFromParameter, dateTimeType, parseDate,
	)
	dateTo, toErr := parseParameter(
		query, dateToParameter, dateTimeType, parseDate,
	)
	offset, offsetErr := parseParameter(
		query, offsetParameter, intType, parsePageCount,
	)
	limit, limitErr := parseParameter(
		query, limitParameter, intType, parsePageCount,
	)

	err := errors.Join(fromErr, toErr, offsetErr, limitErr)
	if err != nil {
		return PageRequest{}, err
	}

	if offset == nil {
		offset = new(int)
	}

	return PageRequest{fields: PageRequestFields{
		DateFrom: dateFrom, DateTo: dateTo, Offset: *offset, Limit: limit,
	}}, nil
}

// parseParameter returns the value of the parameter name, read with parse, or
// nil if the parameter is missing.
func parseParameter[T any](
	query url.Values,
	name, typeName string,
	parse func(name, text string) (T, error),
) (*T, error) {
	values := query[name]
	if len(values) == noValues {
		return nil, nil //nolint:nilnil // A missing parameter is no error.
	}

	if len(values) > oneValue {
		return nil, refused(
			name, typeName, strings.Join(values, valueSeparator),
			"the parameter must be present once", pageRequestSection,
		)
	}

	value, err := parse(name, query.Get(name))
	if err != nil {
		return nil, err
	}

	return &value, nil
}

// parseDate returns the DateTime in text, the value of the parameter name.
func parseDate(name, text string) (types.DateTime, error) {
	date, err := types.NewDateTime(text)

	return date, inField(name, err)
}

// parsePageCount returns the number in text, the value of the parameter name.
func parsePageCount(name, text string) (int, error) {
	return parseCount(name, text, pageRequestSection)
}

// DateFrom returns the parameter date_from, or nil.
func (p PageRequest) DateFrom() *types.DateTime {
	return copyPointer(p.fields.DateFrom)
}

// DateTo returns the parameter date_to, or nil.
func (p PageRequest) DateTo() *types.DateTime {
	return copyPointer(p.fields.DateTo)
}

// Offset returns the parameter offset, or 0 if the request does not have it.
func (p PageRequest) Offset() int { return p.fields.Offset }

// Limit returns the parameter limit, or nil.
func (p PageRequest) Limit() *int { return copyPointer(p.fields.Limit) }

// Write sets the four parameters in query, and keeps every other parameter. A
// parameter that is not set, also an offset of 0, gets its name without a
// value: the URL does not have it then, and request.URL refuses an endpoint URL
// that has it.
func (p PageRequest) Write(query url.Values) {
	for _, name := range []string{
		dateFromParameter, dateToParameter, offsetParameter, limitParameter,
	} {
		query[name] = nil
	}

	if p.fields.DateFrom != nil {
		query.Set(dateFromParameter, p.fields.DateFrom.String())
	}

	if p.fields.DateTo != nil {
		query.Set(dateToParameter, p.fields.DateTo.String())
	}

	if p.fields.Offset != noValues {
		query.Set(offsetParameter, strconv.Itoa(p.fields.Offset))
	}

	if p.fields.Limit != nil {
		query.Set(limitParameter, strconv.Itoa(*p.fields.Limit))
	}
}

// NextURL returns the URL of the page after this one, for the Link header of
// the response. current is the public URL of this request, and maxLimit is the
// maximum number of objects that the server returns, as in X-Limit.
//
// A page holds as many objects as the request asks for, up to maxLimit. A
// request with no limit, or with the limit 0, gets maxLimit.
//
// It keeps every other parameter of current, because "the Link should also
// contain any filters present in the original request". It does not change
// current. Call it only when this is not the last page.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Response.
func (p PageRequest) NextURL(current *url.URL, maxLimit int) *url.URL {
	limit := maxLimit
	if p.fields.Limit != nil && *p.fields.Limit != noValues {
		limit = min(limit, *p.fields.Limit)
	}

	query := current.Query()
	query.Set(offsetParameter, strconv.Itoa(p.fields.Offset+limit))
	query.Set(limitParameter, strconv.Itoa(limit))

	next := *current
	next.RawQuery = query.Encode()

	return &next
}

// copyPointer returns a pointer to a copy of *value, or nil if value is nil, so
// that a value never shares memory with its caller.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
