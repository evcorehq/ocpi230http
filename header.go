package ocpi230http

import (
	"net/http"
	"strings"
)

const oneValue = 1

// singleHeader returns the value of the header name, or an empty text if the
// header is missing. It returns an error if the header is present more than
// once, because then nothing says which value counts.
func singleHeader(
	header http.Header,
	name, typeName, section string,
) (string, error) {
	values := header.Values(name)
	if len(values) > oneValue {
		return "", refused(
			name, typeName, strings.Join(values, ""),
			"the header must be present once", section,
		)
	}

	return header.Get(name), nil
}
