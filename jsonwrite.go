package ocpi230http

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

const (
	objectEnd = '}'
	arrayEnd  = ']'
	comma     = ','
	colon     = ':'
	escape    = '\\'
)

// The parts of the escape of a control character, such as \u000a.
const (
	hexDigits       = "0123456789abcdef"
	highNibbleShift = 4
	nibbleMask      = 0x0f
	firstPrintable  = 0x20
)

// valueWriter appends the JSON text of value to buf.
type valueWriter[T any] func(buf []byte, value T) []byte

// objectWriter writes the fields of one JSON object, in the order of the calls.
type objectWriter struct {
	buf []byte
	// next is the character before the next field: '{' or a comma.
	next byte
}

// startObject starts a JSON object at the end of buf.
func startObject(buf []byte) *objectWriter {
	return &objectWriter{buf: buf, next: objectStart}
}

// key writes the name of the next field.
func (o *objectWriter) key(name string) {
	o.buf = append(o.buf, o.next)
	o.next = comma
	o.buf = append(appendText(o.buf, name), colon)
}

// end closes the object and returns the text. Every class of the spec has a
// required field, so the object is never empty.
func (o *objectWriter) end() []byte { return append(o.buf, objectEnd) }

// writeRequired writes the field name, with the cardinality 1.
func writeRequired[T any](
	obj *objectWriter,
	name string,
	value T,
	write valueWriter[T],
) {
	obj.key(name)
	obj.buf = write(obj.buf, value)
}

// writeOptional writes the field name, with the cardinality "?". It leaves the
// field out if value is nil.
func writeOptional[T any](
	obj *objectWriter,
	name string,
	value *T,
	write valueWriter[T],
) {
	if value != nil {
		writeRequired(obj, name, *value, write)
	}
}

// writeRequiredList writes the field name, with the cardinality "+".
func writeRequiredList[T any](
	obj *objectWriter,
	name string,
	values []T,
	write valueWriter[T],
) {
	obj.key(name)
	obj.buf = appendList(obj.buf, values, write)
}

// writeOptionalList writes the field name, with the cardinality "*". It leaves
// the field out if values is empty.
func writeOptionalList[T any](
	obj *objectWriter,
	name string,
	values []T,
	write valueWriter[T],
) {
	if len(values) != noItems {
		writeRequiredList(obj, name, values, write)
	}
}

// appendList appends values as a JSON array.
func appendList[T any](buf []byte, values []T, write valueWriter[T]) []byte {
	buf = append(buf, arrayStart)

	for i, value := range values {
		if i != noItems {
			buf = append(buf, comma)
		}

		buf = write(buf, value)
	}

	return append(buf, arrayEnd)
}

// appendString appends a value that is a JSON string, such as a CiString or a
// DateTime.
func appendString[T fmt.Stringer](buf []byte, value T) []byte {
	return appendText(buf, value.String())
}

// appendNumber appends a value that is a JSON number.
func appendNumber[T fmt.Stringer](buf []byte, value T) []byte {
	return append(buf, value.String()...)
}

// appendInt appends an int.
func appendInt(buf []byte, value int) []byte {
	return strconv.AppendInt(buf, int64(value), decimalBase)
}

// appendBool appends a boolean.
func appendBool(buf []byte, value bool) []byte {
	return strconv.AppendBool(buf, value)
}

// appendText appends text as a JSON string. It writes U+FFFD for each byte that
// is not valid UTF-8, as encoding/json does. Unlike encoding/json, it does not
// escape "&", so that a URL stays easy to read.
//
// See RFC 8259, section 7.
func appendText(buf []byte, text string) []byte {
	buf = append(buf, textStart)

	for _, char := range text {
		switch {
		case char == textStart || char == escape:
			buf = append(buf, escape, byte(char))
		case char < firstPrintable:
			buf = append(
				buf, escape, 'u', '0', '0',
				hexDigits[char>>highNibbleShift], hexDigits[char&nibbleMask],
			)
		default:
			buf = utf8.AppendRune(buf, char)
		}
	}

	return append(buf, textStart)
}
