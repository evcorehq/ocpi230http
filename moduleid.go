package ocpi230http

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ModuleID("")

const (
	moduleIDType    = "ModuleID"
	moduleIDSection = "Versions module, ModuleID OpenEnum"
)

// ModuleID is the OCPI 2.3.0 OpenEnum ModuleID: the name of a module.
//
// A platform can have custom modules, such as "nltnm-tokens". The spec allows
// them only between parties that agree on them, and advises a prefix such as
// the country code and the party ID. IsKnown tells them apart.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, ModuleID OpenEnum.
type ModuleID string

// The values of [ModuleID] that OCPI 2.3.0 Edition 2 names.
const (
	// ModuleIDCDRs is "cdrs": the module CDRs.
	ModuleIDCDRs ModuleID = "cdrs"
	// ModuleIDChargingProfiles is "chargingprofiles": the module Charging
	// Profiles.
	ModuleIDChargingProfiles ModuleID = "chargingprofiles"
	// ModuleIDCommands is "commands": the module Commands.
	ModuleIDCommands ModuleID = "commands"
	// ModuleIDCredentials is "credentials": the module Credentials and
	// Registration. It is "required for all implementations", and "the role
	// field has no function for this module".
	ModuleIDCredentials ModuleID = "credentials"
	// ModuleIDHubClientInfo is "hubclientinfo": the module Hub Client Info.
	ModuleIDHubClientInfo ModuleID = "hubclientinfo"
	// ModuleIDInvoiceReconciliation is "invoicereconciliation": the module
	// Invoice Reconciliation. The table of ModuleID leaves it out, and the
	// chapter of the module names it.
	ModuleIDInvoiceReconciliation ModuleID = "invoicereconciliation"
	// ModuleIDLocations is "locations": the module Locations.
	ModuleIDLocations ModuleID = "locations"
	// ModuleIDSessions is "sessions": the module Sessions.
	ModuleIDSessions ModuleID = "sessions"
	// ModuleIDTariffs is "tariffs": the module Tariffs.
	ModuleIDTariffs ModuleID = "tariffs"
	// ModuleIDTokens is "tokens": the module Tokens.
	ModuleIDTokens ModuleID = "tokens"
)

// ParseModuleID returns the [ModuleID] whose value is input. It accepts a value
// that the spec does not list.
//
// It returns a [*types.ValidationError] that wraps [types.ErrEmptyValue] if
// input is empty, and [types.ErrInvalidValue] if input is not valid UTF-8 or
// holds a control character.
func ParseModuleID(input string) (ModuleID, error) {
	return parseOpenEnum[ModuleID](input, moduleIDType, moduleIDSection)
}

// IsKnown reports whether the spec names the module.
func (m ModuleID) IsKnown() bool {
	switch m {
	case ModuleIDCDRs, ModuleIDChargingProfiles, ModuleIDCommands,
		ModuleIDCredentials, ModuleIDHubClientInfo,
		ModuleIDInvoiceReconciliation, ModuleIDLocations, ModuleIDSessions,
		ModuleIDTariffs, ModuleIDTokens:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m ModuleID) String() string { return string(m) }
