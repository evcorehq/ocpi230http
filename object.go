package ocpi230http

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

//go:generate go run ./internal/gen/cmd

// Object lists the classes that [Decode] and [Encode] can read and write.
type Object interface {
	Credentials | Version | VersionDetails |
		types.Location | types.EVSE | types.Connector |
		types.Token | types.AuthorizationInfo | types.LocationReferences |
		types.Tariff | types.Session | types.ChargingPreferences |
		types.ChargingPreferencesResponse | types.CDR |
		types.CancelReservation | types.ReserveNow | types.StartSession |
		types.StopSession | types.UnlockConnector | types.CommandResponse |
		types.CommandResult | types.SetChargingProfile |
		types.ActiveChargingProfile | types.ChargingProfileResponse |
		types.ActiveChargingProfileResult | types.ChargingProfileResult |
		types.ClearProfileResult | types.ClientInfo |
		types.InvoiceReconciliationRecord
}

// Decoded is an object that [Decode] has read.
type Decoded[T Object] struct {
	// Value is the object.
	Value T
	// Unknown holds the fields, at any depth, that the spec does not name.
	// [Encode] never writes them.
	Unknown []UnknownField
}

// DecodedItem is one item of a list that [DecodeList] has read.
type DecodedItem[T Object] struct {
	Decoded[T]

	// Err holds the faults of the item, as [Decode] returns them. If it is not
	// nil, Value is the zero value.
	Err error
}

// codec reads and writes the class T.
type codec[T any] struct {
	read  valueReader[T]
	write valueWriter[T]
}

// codecOf returns the codec of T.
func codecOf[T Object]() codec[T] {
	var found any

	switch class := any((*T)(nil)).(type) {
	case *Credentials:
		found = codec[Credentials]{
			read: readCredentials, write: writeCredentials,
		}
	case *Version:
		found = codec[Version]{read: readVersion, write: writeVersion}
	case *VersionDetails:
		found = codec[VersionDetails]{
			read: readVersionDetails, write: writeVersionDetails,
		}
	default:
		found = typesCodec(class)
	}

	result, _ := found.(codec[T]) //nolint:revive // It is the codec of T.

	return result
}

// Decode reads data, the body of a request or the Data of a [Response], as the
// object T.
//
// It returns an error that wraps [ErrInvalidJSON] if data is not valid JSON or
// is empty. For any other fault it returns an error that joins one
// [*types.ValidationError] for each field that is wrong, at any depth. Its
// Field is the path from the top of the object, such as "roles[0].party_id".
// The error wraps:
//   - [types.ErrEmptyValue] if a required field is missing or null, or if a
//     list that needs an item has none.
//   - [types.ErrInvalidValue] if a field has the wrong JSON type or breaks a
//     rule of its type.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, JSON / HTTP implementation
// guide.
func Decode[T Object](data json.RawMessage) (Decoded[T], error) {
	raw, err := parseJSON(data)
	if err != nil {
		return Decoded[T]{}, err
	}

	return readObject(raw, codecOf[T]().read)
}

// readObject reads raw, valid JSON with no space around it, with read.
func readObject[T Object](
	raw json.RawMessage,
	read valueReader[T],
) (Decoded[T], error) {
	dec := &decoder{errs: nil, unknown: nil}

	value, ok := read(dec, "", raw)
	if !ok {
		return Decoded[T]{}, dec.err()
	}

	return Decoded[T]{Value: value, Unknown: dec.unknown}, nil
}

// DecodeList reads data, the Data of a [Response], as a list of T. It returns
// an item for each item of the list, in the same order. An item with a fault
// has it in Err, so one bad item does not cost the others.
//
// A list that is missing or null is empty.
//
// It returns an error only if there is no list: one that wraps [ErrInvalidJSON]
// if data is not valid JSON, or a [*types.ValidationError] if data is another
// JSON value.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func DecodeList[T Object](data json.RawMessage) ([]DecodedItem[T], error) {
	if data == nil || string(data) == jsonNull {
		return nil, nil
	}

	raw, err := parseJSON(data)
	if err != nil {
		return nil, err
	}

	dec := &decoder{errs: nil, unknown: nil}

	list, ok := openList(dec, "", raw)
	if !ok {
		return nil, dec.err()
	}

	read := codecOf[T]().read

	items := make([]DecodedItem[T], len(list))
	for i, each := range list {
		items[i].Decoded, items[i].Err = readObject(each, read)
	}

	return items, nil
}

// Encode returns the JSON text of value, for the body of a request or the Data
// of a [Response]. It leaves out an optional field that has no value.
//
// It returns the faults that [Decode] would find in the text, so that a program
// cannot send what this package refuses, such as an object with a required
// field that was never set.
func Encode[T Object](value T) (json.RawMessage, error) {
	each := codecOf[T]()
	text := json.RawMessage(each.write(nil, value))

	_, err := readObject(text, each.read)
	if err != nil {
		return nil, err
	}

	return text, nil
}

// EncodeList returns the JSON text of values, for the Data of a [Response]. The
// text is [] if values is empty.
//
// It returns the faults of every item, as [Encode] does. The path of each fault
// starts with the item, such as "[2].url".
func EncodeList[T Object](values []T) (json.RawMessage, error) {
	each := codecOf[T]()
	text := json.RawMessage(appendList(nil, values, each.write))
	dec := &decoder{errs: nil, unknown: nil}

	_ = readList(dec, "", text, each.read)

	err := dec.err()
	if err != nil {
		return nil, err
	}

	return text, nil
}
