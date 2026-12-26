package ocpi230http

import "encoding/json"

// UnknownField is a field of a JSON object that OCPI 2.3.0 does not name.
//
// The spec forbids refusing a message because of such a field, and encourages
// platforms to add fields. This package gives them to the caller, who can store
// or log them, and never writes them.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Non-specified JSON fields.
type UnknownField struct {
	// Path is the path to the field from the top of the object, for example
	// "roles[0].business_details.phone".
	Path string
	// Value is the JSON value, exactly as received. It can identify a driver,
	// so be careful when you log it.
	Value json.RawMessage
}
