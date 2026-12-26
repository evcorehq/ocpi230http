package ocpi230http

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

const (
	versionField          = "version"
	endpointsField        = "endpoints"
	identifierField       = "identifier"
	urlField              = "url"
	roleField             = "role"
	urlType               = "URL"
	urlSection            = "Types, URL"
	versionSection        = "Versions module, Version class"
	versionDetailsSection = "Versions module, Version details endpoint, Data"
	endpointSection       = "Versions module, Endpoint class"
)

// Version is the OCPI 2.3.0 class Version: a version that a platform supports,
// and where its details are. The version information endpoint returns a list of
// them.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, Version class.
type Version struct {
	// Version is version, required: "The version number."
	Version VersionNumber
	// Url is url, required: "URL to the endpoint containing version specific
	// information."
	Url types.URL
}

// VersionDetails is what the version details endpoint of OCPI 2.3.0 returns:
// the modules that a platform implements for one version. The spec gives this
// class no name.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, Version details endpoint.
type VersionDetails struct {
	// Version is version, required: "The version number."
	Version VersionNumber
	// Endpoints is endpoints, at least one: "A list of supported endpoints for
	// this version."
	Endpoints []Endpoint
}

// Endpoint is the OCPI 2.3.0 class Endpoint: one side of one module, and its
// URL.
//
// Spec: OCPI 2.3.0 Edition 2, Versions module, Endpoint class.
type Endpoint struct {
	// Identifier is identifier, required: "Endpoint identifier."
	Identifier ModuleID
	// Role is role, required: "Interface role this endpoint implements." It
	// means nothing for the module credentials. The spec advises to send
	// [InterfaceRoleSender] there, and to ignore what another platform sends.
	Role InterfaceRole
	// Url is url, required: "URL to the endpoint."
	Url types.URL
}

// readVersion reads a Version.
func readVersion(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (Version, bool) {
	obj, ok := dec.openObject(path, raw, "Version", versionSection)
	if !ok {
		return Version{Version: "", Url: types.URL{}}, false
	}

	return build(obj, Version{
		Version: required(obj, versionField, readVersionNumber),
		Url:     required(obj, urlField, readURL),
	}, noRule)
}

// writeVersion writes a Version.
func writeVersion(buf []byte, value Version) []byte {
	obj := startObject(buf)
	writeRequired(obj, versionField, value.Version, appendString)
	writeRequired(obj, urlField, value.Url, appendString)

	return obj.end()
}

// readVersionDetails reads a VersionDetails.
func readVersionDetails(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (VersionDetails, bool) {
	obj, ok := dec.openObject(
		path, raw, "VersionDetails", versionDetailsSection,
	)
	if !ok {
		return VersionDetails{Version: "", Endpoints: nil}, false
	}

	return build(obj, VersionDetails{
		Version:   required(obj, versionField, readVersionNumber),
		Endpoints: requiredList(obj, endpointsField, readEndpoint),
	}, noRule)
}

// writeVersionDetails writes a VersionDetails.
func writeVersionDetails(buf []byte, value VersionDetails) []byte {
	obj := startObject(buf)
	writeRequired(obj, versionField, value.Version, appendString)
	writeRequiredList(obj, endpointsField, value.Endpoints, writeEndpoint)

	return obj.end()
}

// readEndpoint reads an Endpoint.
func readEndpoint(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (Endpoint, bool) {
	obj, ok := dec.openObject(path, raw, "Endpoint", endpointSection)
	if !ok {
		return Endpoint{Identifier: "", Role: "", Url: types.URL{}}, false
	}

	return build(obj, Endpoint{
		Identifier: required(
			obj, identifierField,
			textOf(moduleIDType, moduleIDSection, ParseModuleID),
		),
		Role: required(
			obj, roleField,
			textOf(interfaceRoleType, interfaceRoleSection, ParseInterfaceRole),
		),
		Url: required(obj, urlField, readURL),
	}, noRule)
}

// writeEndpoint writes an Endpoint.
func writeEndpoint(buf []byte, value Endpoint) []byte {
	obj := startObject(buf)
	writeRequired(obj, identifierField, value.Identifier, appendString)
	writeRequired(obj, roleField, value.Role, appendString)
	writeRequired(obj, urlField, value.Url, appendString)

	return obj.end()
}

// readVersionNumber reads a VersionNumber.
func readVersionNumber(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (VersionNumber, bool) {
	return textOf(
		versionNumberType, versionNumberSection, ParseVersionNumber,
	)(dec, path, raw)
}

// readURL reads a URL.
func readURL(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (types.URL, bool) {
	return textOf(urlType, urlSection, types.NewURL)(dec, path, raw)
}
