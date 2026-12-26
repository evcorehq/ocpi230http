package ocpi230http

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

const (
	versionField   = "version"
	urlField       = "url"
	urlType        = "URL"
	urlSection     = "Types, URL"
	versionSection = "Versions module, Version class"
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
