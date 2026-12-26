package ocpi230http

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = InterfaceRole("")

const (
	interfaceRoleType    = "InterfaceRole"
	interfaceRoleSection = "Versions module, InterfaceRole enum"
)

// InterfaceRole is the OCPI 2.3.0 enum InterfaceRole: the side of a module that
// an [Endpoint] implements.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, InterfaceRole enum.
type InterfaceRole string

// The values of [InterfaceRole], as OCPI 2.3.0 Edition 2 lists them.
const (
	// InterfaceRoleSender is "SENDER": "Interface implemented by the owner of
	// data, so the Receiver can Pull information from the data Sender/owner."
	InterfaceRoleSender InterfaceRole = "SENDER"
	// InterfaceRoleReceiver is "RECEIVER": "Interface implemented by the
	// receiver of data, so the Sender/owner can Push information to the
	// Receiver."
	InterfaceRoleReceiver InterfaceRole = "RECEIVER"
)

// ParseInterfaceRole returns the [InterfaceRole] whose value is exactly input.
// The match is case-sensitive.
//
// It returns a [*types.ValidationError] that wraps [types.ErrEmptyValue] if
// input is empty, and [types.ErrInvalidValue] if the spec does not list input.
func ParseInterfaceRole(input string) (InterfaceRole, error) {
	role := InterfaceRole(input)
	if role.IsValid() {
		return role, nil
	}

	return "", refused(
		"", interfaceRoleType, input,
		"the value must be one that the enum lists", interfaceRoleSection,
	)
}

// IsValid reports whether the spec lists the value.
func (r InterfaceRole) IsValid() bool {
	return r == InterfaceRoleSender || r == InterfaceRoleReceiver
}

// String returns the value as written in the spec.
func (r InterfaceRole) String() string { return string(r) }
