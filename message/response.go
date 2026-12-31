package message

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	responseFormatSection = "Transport and format, Response format"
	totalCountHeader      = "X-Total-Count"
	pageLimitHeader       = "X-Limit"
	locationHeader        = "Location"
	urlType               = "URL"
	intType               = "int"
	paginatedSection      = "Transport and format, Paginated Response"
	uniqueIDsSection      = "Transport and format, Unique message IDs"
	httpStatusSection     = "Status codes"

	// firstStatus and lastStatus are the range of the HTTP status codes that
	// end a request.
	firstStatus = 200
	lastStatus  = 599
	// noCount is the lowest number in a header of a page.
	noCount = 0
	// afterSuccess is the first HTTP status code after the range 2xx.
	afterSuccess = 300
)

// ErrNoSuccess is the error for a response that has no list or object, because
// its HTTP status code is not 2xx or its OCPI status code is not 1xxx. The spec
// says that its data then "is unspecified". Use [errors.Is]
// to check for it.
var ErrNoSuccess = errors.New("the response does not report success")

// Response is the complete HTTP response to a request of a module.
//
// [NewListResponse] and [NewObjectResponse] create the ones with data. Create
// the others, such as the response to a PUT or an error, from the fields.
type Response struct {
	// HTTPStatus is the HTTP status code. For a PUT the spec advises 201 when
	// the object is new, and 200 when it is not. For a GET of an object that
	// does not exist it advises 404.
	HTTPStatus int
	// Headers holds the message IDs and the parties. [Headers.Reply] gives them
	// from those of the request.
	Headers Headers
	// Page holds the headers of a page. Only the response to a request for
	// a list has them.
	Page ocpi230http.PageResponse
	// Location is the header Location, or nil. The response to the POST of a
	// CDR has it: the "URL to the newly created CDR in the eMSP's system".
	Location *types.URL
	// Body is the response format, with the OCPI status code and the data.
	Body ocpi230http.Response
}

// ListResponseFields holds the fields of the response to a request for a
// list.
type ListResponseFields[T ocpi230http.Object] struct {
	// Headers holds the message IDs and the parties, required.
	Headers Headers
	// Page holds the headers of the page. TotalCount and Limit are required.
	// Next is required on every page but the last.
	Page ocpi230http.PageResponse
	// Objects holds the objects of the page. It can be empty.
	Objects []T
	// Timestamp is the time of the response, required.
	Timestamp types.DateTime
}

// NewListResponse creates the response to a request for a list, with the
// HTTP status 200 and the OCPI status 1000.
//
// It returns an error that joins one [*types.ValidationError] for each fault: a
// TotalCount or a Limit that is not set, which wraps [types.ErrEmptyValue], or
// that is below 0, which wraps [types.ErrInvalidValue], and those of
// [ocpi230http.EncodeList]. [Response.Write] checks the rest.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Response.
func NewListResponse[T ocpi230http.Object](
	fields ListResponseFields[T],
) (Response, error) {
	data, dataErr := ocpi230http.EncodeList(fields.Objects)

	err := errors.Join(
		needCount(totalCountHeader, fields.Page.TotalCount),
		needCount(pageLimitHeader, fields.Page.Limit),
		checkPage(fields.Page), dataErr,
	)
	if err != nil {
		return Response{}, err
	}

	created := successOf(fields.Headers, data, fields.Timestamp)
	created.Page = fields.Page

	return created, nil
}

// needCount returns an error if the header name of a page has no number.
func needCount(name string, count *int) error {
	if count != nil {
		return nil
	}

	return missing(name, intType, paginatedSection)
}

// checkPage returns an error for each number of page that is below 0.
func checkPage(page ocpi230http.PageResponse) error {
	return errors.Join(
		checkCount(totalCountHeader, page.TotalCount),
		checkCount(pageLimitHeader, page.Limit),
	)
}

// checkCount returns an error if the header name of a page has a number below
// 0. A header without a number is no error.
func checkCount(name string, count *int) error {
	if count == nil || *count >= noCount {
		return nil
	}

	return &types.ValidationError{
		Field: name, Type: intType, Value: strconv.Itoa(*count),
		Rule:    "the number must be 0 or more",
		Section: paginatedSection, Err: types.ErrInvalidValue,
	}
}

// ObjectResponseFields holds the fields of the response to a request for one
// object. Each one is required.
type ObjectResponseFields[T ocpi230http.Object] struct {
	// Headers holds the message IDs and the parties.
	Headers Headers
	// Object is the object that the request names.
	Object T
	// Timestamp is the time of the response.
	Timestamp types.DateTime
}

// NewObjectResponse creates the response to a request for one object, with
// the HTTP status 200 and the OCPI status 1000. It returns the errors of
// [ocpi230http.Encode]. [Response.Write] checks the rest.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func NewObjectResponse[T ocpi230http.Object](
	fields ObjectResponseFields[T],
) (Response, error) {
	data, err := ocpi230http.Encode(fields.Object)
	if err != nil {
		return Response{}, err
	}

	return successOf(fields.Headers, data, fields.Timestamp), nil
}

// successOf returns the response with data.
func successOf(
	headers Headers, data json.RawMessage, timestamp types.DateTime,
) Response {
	return Response{
		HTTPStatus: http.StatusOK,
		Headers:    headers,
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Location: nil,
		Body: ocpi230http.Response{
			Data: data, StatusCode: ocpi230http.StatusCodeSuccess,
			StatusMessage: nil, Timestamp: timestamp, Unknown: nil,
		},
	}
}

// Write writes the response: the headers, the HTTP status code and the body.
//
// It returns an error that joins one [*types.ValidationError] for each fault:
// an HTTP status code that is not from 200 to 599 or that allows no body (204,
// 205 and 304), an ID or a Location that was never set, a TotalCount or a Limit
// below 0, and those of [ocpi230http.Response.JSON]. It then writes nothing. It
// also returns the error of a writer that fails.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func (r Response) Write(writer http.ResponseWriter) error {
	body, bodyErr := r.Body.JSON()

	err := errors.Join(
		checkStatus(r.HTTPStatus), r.Headers.check(), checkPage(r.Page),
		r.checkLocation(), bodyErr,
	)
	if err != nil {
		return err
	}

	r.Headers.write(writer.Header())
	r.Page.Write(writer.Header())
	r.writeLocation(writer.Header())
	writer.Header().Set(contentTypeHeader, jsonMediaType)
	writer.WriteHeader(r.HTTPStatus)

	_, err = writer.Write(body)
	if err != nil {
		return fmt.Errorf("write the body: %w", err)
	}

	return nil
}

// CheckSuccess returns an error that wraps [ErrNoSuccess] if the response does
// not report success. Use it for a response without data, such as the one to a
// PUT: [ListIn] and [ObjectIn] call it for the others.
//
// Success is an HTTP status code 2xx with an OCPI status code 1xxx.
//
// Spec: OCPI 2.3.0 Edition 2, Status codes.
func (r Response) CheckSuccess() error {
	if r.HTTPStatus < firstStatus || r.HTTPStatus >= afterSuccess ||
		!r.Body.StatusCode.IsSuccess() {
		return fmt.Errorf(
			"%w: HTTP %d, OCPI %s", ErrNoSuccess, r.HTTPStatus,
			r.Body.StatusCode,
		)
	}

	return nil
}

// checkLocation returns an error if the header Location has a URL that was
// never set.
func (r Response) checkLocation() error {
	if r.Location == nil || r.Location.Value() != noText {
		return nil
	}

	return missing(locationHeader, urlType, responseFormatSection)
}

// writeLocation sets the header Location, or removes it if there is none.
func (r Response) writeLocation(header http.Header) {
	header.Del(locationHeader)

	if r.Location != nil {
		header.Set(locationHeader, r.Location.Value())
	}
}

// parseLocation returns the header Location, or nil if there is none.
func parseLocation(header http.Header) (*types.URL, error) {
	// A header and a query have the same form: names with a list of values.
	location, err := request.ReadQuery(
		responseFormatSection, locationHeader, urlType, url.Values(header),
		types.NewURL,
	)
	if err != nil || location.Value() == noText {
		return nil, err
	}

	return &location, nil
}

// checkStatus returns an error if status cannot end a request with a body. A
// [http.ResponseWriter] panics for some of these numbers.
func checkStatus(status int) error {
	rule := "the number must be from 200 to 599"

	switch status {
	case http.StatusNoContent, http.StatusResetContent,
		http.StatusNotModified:
		rule = "the HTTP status code must allow a body"
	default:
		if firstStatus <= status && status <= lastStatus {
			return nil
		}
	}

	return &types.ValidationError{
		Field: "HTTP status code", Type: intType, Value: strconv.Itoa(status),
		Rule: rule, Section: httpStatusSection, Err: types.ErrInvalidValue,
	}
}

// ReadResponse reads the HTTP response to a request with the headers sent. It
// reads the whole body and does not close it. Limit its size first.
//
// If the body cannot be read, it returns only an error that wraps that of the
// body, for example a [*http.MaxBytesError].
//
// It returns an error that wraps [ocpi230http.ErrInvalidJSON] if the body is
// not valid JSON, as in many errors of a proxy. The HTTP status code of
// received then tells more. For any other fault it returns an error that joins
// one [*types.ValidationError] for each one:
//   - the errors of [ParseHeaders], [ocpi230http.ParsePageResponse] and
//     [ocpi230http.ParseResponse].
//   - a message ID that is not the one of the request: "the response to this
//     request SHALL contain the same ID".
//   - a header Location that is not a [types.URL].
//   - a Content-Type that is not "application/json".
//
// A response that reports an error is no error here. [ListIn], [ObjectIn]
// and [Response.CheckSuccess] return [ErrNoSuccess] for it.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func ReadResponse(received *http.Response, sent Headers) (Response, error) {
	text, err := io.ReadAll(received.Body)
	if err != nil {
		return Response{}, fmt.Errorf("read the body: %w", err)
	}

	headers, headersErr := ParseHeaders(received.Header)
	location, locationErr := parseLocation(received.Header)
	page, pageErr := ocpi230http.ParsePageResponse(received.Header)
	body, bodyErr := ocpi230http.ParseResponse(text)

	if headersErr == nil {
		headersErr = checkSameIDs(headers.IDs, sent.IDs)
	}

	err = errors.Join(
		headersErr, pageErr, locationErr,
		checkContentType(received.Header, responseFormatSection), bodyErr,
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		HTTPStatus: received.StatusCode, Headers: headers, Page: page,
		Location: location, Body: body,
	}, nil
}

// checkSameIDs returns an error for each ID of a response that is not the one
// of its request.
func checkSameIDs(got, sent ocpi230http.MessageIDs) error {
	return errors.Join(
		checkSameID("X-Request-ID", got.RequestId(), sent.RequestId()),
		checkSameID(
			"X-Correlation-ID", got.CorrelationId(), sent.CorrelationId(),
		),
	)
}

// checkSameID returns an error if got, the ID in the header name, is not sent.
func checkSameID(name, got, sent string) error {
	if got == sent {
		return nil
	}

	return &types.ValidationError{
		Field: name, Type: "String", Value: got,
		Rule:    "the response must have the ID of its request",
		Section: uniqueIDsSection, Err: types.ErrInvalidValue,
	}
}

// ListIn returns the objects in the response to a request for a list. T is the
// class that the module lists. An item with a fault has it in Err, so one bad
// object does not cost the others.
//
// It returns [ErrNoSuccess] if the response does not report success, and the
// errors of [ocpi230http.DecodeList] if its data is not a list. Data that is
// missing is an empty list, because the spec lets a list be left out.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Paginated Response.
func ListIn[T ocpi230http.Object](
	response Response,
) ([]ocpi230http.DecodedItem[T], error) {
	err := response.CheckSuccess()
	if err != nil {
		return nil, err
	}

	return ocpi230http.DecodeList[T](response.Body.Data)
}

// ObjectIn returns the object in the response to a request for one object. T
// is the class that the request names.
//
// It returns [ErrNoSuccess] if the response does not report success, and the
// errors of [ocpi230http.Decode] if its data is not a T. Data that is missing
// gives a [*types.ValidationError] that wraps [types.ErrEmptyValue].
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func ObjectIn[T ocpi230http.Object](
	response Response,
) (ocpi230http.Decoded[T], error) {
	err := response.CheckSuccess()
	if err != nil {
		return ocpi230http.Decoded[T]{}, err
	}

	if response.Body.Data == nil {
		return ocpi230http.Decoded[T]{}, missing(
			"data", "Object", responseFormatSection,
		)
	}

	return ocpi230http.Decode[T](response.Body.Data)
}
