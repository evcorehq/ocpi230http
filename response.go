package ocpi230http

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	types "github.com/evcorehq/ocpi230types"
)

const (
	dataField            = "data"
	statusCodeField      = "status_code"
	statusMessageField   = "status_message"
	timestampField       = "timestamp"
	dateTimeSection      = "Types, DateTime"
	responseType         = "Response format"
	responseSection      = "Transport and format, Response format"
	invalidJSONWithCause = "%w: %w"

	// fieldsSize is room for every field but data.
	fieldsSize = 128
)

// ErrInvalidJSON is the error for a body that is not valid JSON.
//
// It is an error of its own because the answer differs: "When a message does
// not contain a valid JSON string, the HTTP error 400 - Bad request MUST be
// returned." For valid JSON with a wrong field, the answer has an OCPI status
// code, such as [StatusCodeInvalidParameters], and "an HTTP error status code
// MUST NOT be returned".
//
// Spec: OCPI 2.3.0 Edition 2, Status codes.
var ErrInvalidJSON = errors.New("the body is not valid JSON")

// errNotUTF8 is the cause of an [ErrInvalidJSON]. RFC 8259, section 8.1,
// requires UTF-8, and encoding/json does not check it.
var errNotUTF8 = errors.New("the text is not valid UTF-8")

// Response is the response format: the JSON object that every OCPI response
// has as its body.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
type Response struct {
	// Data is data: the JSON text of the object or the list that the request
	// asked for. It is nil if the field is missing or null.
	Data json.RawMessage
	// StatusCode is status_code: "OCPI status code [...] indicates how the
	// request was handled." It is not the HTTP status code.
	StatusCode StatusCode
	// StatusMessage is status_message: "An optional status message which may
	// help when debugging."
	StatusMessage *types.String
	// Timestamp is timestamp: "The time this message was generated."
	Timestamp types.DateTime
	// Unknown holds the fields of a parsed response that the spec does not
	// name. It leaves out those inside Data. [Response.JSON] never writes them.
	Unknown []UnknownField
}

// ParseResponse returns the response in body.
//
// It accepts any Data, or none, for every status code: the spec advises it,
// because it does not say for each request what the field holds.
//
// It returns an error that wraps [ErrInvalidJSON] if body is not valid JSON.
// For any other fault it returns an error that joins one
// [*types.ValidationError] for each field that wraps:
//   - [types.ErrEmptyValue] if status_code or timestamp is missing or null.
//   - [types.ErrInvalidValue] if a field has the wrong type or breaks a rule of
//     its type.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func ParseResponse(body []byte) (Response, error) {
	raw, err := parseJSON(body)
	if err != nil {
		return Response{}, err
	}

	dec := &decoder{errs: nil, unknown: nil}

	response, ok := readResponse(dec, raw)
	if !ok {
		return Response{}, dec.err()
	}

	response.Unknown = dec.unknown

	return response, nil
}

// readResponse reads raw as the response format.
func readResponse(dec *decoder, raw json.RawMessage) (Response, bool) {
	obj, ok := dec.openObject("", raw, responseType, responseSection)
	if !ok {
		var none Response

		return none, false
	}

	return build(obj, Response{
		Data:       obj.take(dataField),
		StatusCode: required(obj, statusCodeField, readStatusCode),
		StatusMessage: optional(
			obj, statusMessageField,
			textOf("string", "Types, string", types.NewString),
		),
		Timestamp: required(
			obj, timestampField,
			textOf(dateTimeType, dateTimeSection, types.NewDateTime),
		),
		Unknown: nil,
	}, func(response Response) (Response, error) {
		return response, checkTimestamp(response.Timestamp)
	})
}

// readStatusCode reads an OCPI status code.
func readStatusCode(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (StatusCode, bool) {
	number, ok := readInt(dec, path, raw)
	if !ok {
		return noStatusCode, false
	}

	code, err := NewStatusCode(number)
	if err != nil {
		dec.errs = append(dec.errs, inField(path, err))

		return noStatusCode, false
	}

	return code, true
}

// parseJSON returns body without the space around it, or an error that wraps
// [ErrInvalidJSON].
func parseJSON(body []byte) (json.RawMessage, error) {
	if !utf8.Valid(body) {
		return nil, fmt.Errorf(invalidJSONWithCause, ErrInvalidJSON, errNotUTF8)
	}

	var raw json.RawMessage

	err := json.Unmarshal(body, &raw)
	if err != nil {
		return nil, fmt.Errorf(invalidJSONWithCause, ErrInvalidJSON, err)
	}

	return raw, nil
}

// JSON returns the body of the response. It leaves out Data and StatusMessage
// if they are nil.
//
// It returns an error that wraps [ErrInvalidJSON] if Data is not valid JSON. It
// returns a [*types.ValidationError] that wraps:
//   - [types.ErrInvalidValue] if StatusCode is not from 1000 to 4999.
//   - [types.ErrEmptyValue] if Timestamp is the zero value.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func (r Response) JSON() ([]byte, error) {
	_, codeErr := NewStatusCode(int(r.StatusCode))

	err := errors.Join(
		checkData(r.Data),
		inField(statusCodeField, codeErr),
		checkTimestamp(r.Timestamp),
	)
	if err != nil {
		return nil, err
	}

	obj := startObject(make([]byte, noItems, len(r.Data)+fieldsSize))
	if r.Data != nil {
		writeRequired(obj, dataField, r.Data, appendRaw)
	}

	writeRequired(obj, statusCodeField, int(r.StatusCode), appendInt)
	writeOptional(obj, statusMessageField, r.StatusMessage, appendString)
	writeRequired(obj, timestampField, r.Timestamp, appendString)

	return obj.end(), nil
}

// appendRaw appends JSON text.
func appendRaw(buf []byte, value json.RawMessage) []byte {
	return append(buf, value...)
}

// checkData returns an error if data is not valid JSON. Data can be nil.
func checkData(data json.RawMessage) error {
	if data == nil {
		return nil
	}

	_, err := parseJSON(data)
	if err != nil {
		return fmt.Errorf("%s: %w", dataField, err)
	}

	return nil
}

// checkTimestamp returns an error if timestamp is the zero value.
func checkTimestamp(timestamp types.DateTime) error {
	if !timestamp.Time().IsZero() {
		return nil
	}

	return refused(
		timestampField, dateTimeType, "", "the field must be present",
		responseSection,
	)
}
