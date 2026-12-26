package ocpi230http

import (
	"net/http"
	"strings"
)

const (
	noValues = 0
	oneValue = 1
)

// singleHeader returns the value of the header name, and true if the header is
// present. It returns an error if the header is present more than once,
// because then nothing says which value counts.
func singleHeader(
	header http.Header,
	name, typeName, section string,
) (string, bool, error) {
	values := header.Values(name)
	if len(values) > oneValue {
		return "", true, refused(
			name, typeName, strings.Join(values, ""),
			"the header must be present once", section,
		)
	}

	return header.Get(name), len(values) != noValues, nil
}
