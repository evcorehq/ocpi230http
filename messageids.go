package ocpi230http

import (
	"errors"
	"net/http"
)

const (
	requestIdHeader     = "X-Request-ID"
	correlationIdHeader = "X-Correlation-ID"
	messageIdType       = "String"
	messageIDsSection   = "Transport and format, Unique message IDs"
)

// MessageIDsFields holds the fields of a [MessageIDs].
type MessageIDsFields struct {
	// RequestId is X-Request-ID, required: "Every request SHALL contain a
	// unique request ID, the response to this request SHALL contain the same
	// ID."
	RequestId string
	// CorrelationId is X-Correlation-ID, required: "Every request/response
	// SHALL contain a unique correlation ID, every response to this request
	// SHALL contain the same ID."
	CorrelationId string
}

// MessageIDs holds the two IDs that every request and every response of OCPI
// 2.3.0 has, to help with debugging.
//
// A response repeats both IDs of its request. A Hub that forwards a request
// keeps the correlation ID and gives the request a new request ID.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Unique message IDs.
type MessageIDs struct {
	requestId     string
	correlationId string
}

// NewMessageIDs creates a [MessageIDs]. It returns an error that joins one
// [*types.ValidationError] for each empty ID, which wraps
// [types.ErrEmptyValue].
//
// The spec gives the IDs no form and no length. It only advises a UUID, so
// every other text is accepted.
func NewMessageIDs(fields MessageIDsFields) (MessageIDs, error) {
	err := errors.Join(
		checkMessageId(requestIdHeader, fields.RequestId),
		checkMessageId(correlationIdHeader, fields.CorrelationId),
	)
	if err != nil {
		return MessageIDs{}, err
	}

	return MessageIDs{
		requestId:     fields.RequestId,
		correlationId: fields.CorrelationId,
	}, nil
}

// checkMessageId returns an error if value, the ID in the header name, is
// empty.
func checkMessageId(name, value string) error {
	if value != "" {
		return nil
	}

	return refused(
		name, messageIdType, value,
		"every request and every response must have the ID", messageIDsSection,
	)
}

// ParseMessageIDs returns the IDs in the headers of a request or a response.
//
// It returns an error that joins one [*types.ValidationError] for each header
// that is missing or empty, which wraps [types.ErrEmptyValue], or that is
// present twice, which wraps [types.ErrInvalidValue]. The spec does not say how
// to answer a request without the IDs, so the caller decides.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Unique message IDs.
func ParseMessageIDs(header http.Header) (MessageIDs, error) {
	requestId, requestErr := parseMessageId(header, requestIdHeader)
	correlationId, correlationErr := parseMessageId(header, correlationIdHeader)

	err := errors.Join(requestErr, correlationErr)
	if err != nil {
		return MessageIDs{}, err
	}

	return MessageIDs{requestId: requestId, correlationId: correlationId}, nil
}

// parseMessageId returns the ID in the header name.
func parseMessageId(header http.Header, name string) (string, error) {
	value, _, err := singleHeader(
		header, name, messageIdType, messageIDsSection,
	)
	if err != nil {
		return "", err
	}

	return value, checkMessageId(name, value)
}

// RequestId returns the value of X-Request-ID.
func (m MessageIDs) RequestId() string { return m.requestId }

// CorrelationId returns the value of X-Correlation-ID.
func (m MessageIDs) CorrelationId() string { return m.correlationId }

// Write sets both headers. It replaces the values that are already there.
func (m MessageIDs) Write(header http.Header) {
	header.Set(requestIdHeader, m.requestId)
	header.Set(correlationIdHeader, m.correlationId)
}
