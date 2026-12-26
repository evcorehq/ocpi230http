package ocpi230http

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = VersionNumber("")

const (
	versionNumberType    = "VersionNumber"
	versionNumberSection = "Versions module, VersionNumber OpenEnum"
)

// VersionNumber is the OCPI 2.3.0 OpenEnum VersionNumber: "List of known
// versions."
//
// A platform can support a version that the spec does not list, such as a later
// one. IsKnown tells the two apart.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, VersionNumber OpenEnum.
type VersionNumber string

// The values of [VersionNumber] that OCPI 2.3.0 Edition 2 lists.
const (
	// VersionNumber20 is "2.0": "OCPI version 2.0".
	VersionNumber20 VersionNumber = "2.0"
	// VersionNumber21 is "2.1": "OCPI version 2.1 (DEPRECATED, do not use, use
	// 2.1.1 instead)".
	VersionNumber21 VersionNumber = "2.1"
	// VersionNumber211 is "2.1.1": "OCPI version 2.1.1".
	VersionNumber211 VersionNumber = "2.1.1"
	// VersionNumber22 is "2.2": "OCPI version 2.2 (DEPRECATED, do not use, use
	// 2.2.1 instead)".
	VersionNumber22 VersionNumber = "2.2"
	// VersionNumber221 is "2.2.1": "OCPI version 2.2.1".
	VersionNumber221 VersionNumber = "2.2.1"
	// VersionNumber230 is "2.3.0": "OCPI version 2.3.0 (this version)".
	VersionNumber230 VersionNumber = "2.3.0"
)

// ParseVersionNumber returns the [VersionNumber] whose value is input. It
// accepts a value that the spec does not list.
//
// It returns a [*types.ValidationError] that wraps [types.ErrEmptyValue] if
// input is empty, and [types.ErrInvalidValue] if input is not valid UTF-8 or
// holds a control character.
func ParseVersionNumber(input string) (VersionNumber, error) {
	return parseOpenEnum[VersionNumber](
		input, versionNumberType, versionNumberSection,
	)
}

// IsKnown reports whether the spec lists the value.
func (v VersionNumber) IsKnown() bool {
	switch v {
	case VersionNumber20, VersionNumber21, VersionNumber211, VersionNumber22,
		VersionNumber221, VersionNumber230:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (v VersionNumber) String() string { return string(v) }
