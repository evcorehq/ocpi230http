package ocpi230http

import (
	"net/url"
	"slices"
	"strings"
)

const (
	// linkSpace holds the characters that can stand around the parts of a
	// link.
	linkSpace = " \t"
	// linkSeparators can stand between two links. A list can have empty
	// elements (RFC 9110, section 5.6.1).
	linkSeparators = linkSpace + ","
	relParameter   = "rel"
	nextRelation   = "next"
)

// link is one link of a Link header.
type link struct {
	target     *url.URL
	parameters string
}

// parseNextLink returns the URL of the first link with the relation "next" in
// values, the Link headers of a response, or nil if there is none (RFC 8288,
// section 3).
func parseNextLink(values []string) (*url.URL, error) {
	var links []link

	for _, value := range values {
		found, ok := splitLinks(value)
		if !ok {
			return nil, refusedLink(value)
		}

		links = append(links, found...)
	}

	for _, candidate := range links {
		if isNext(candidate.parameters) {
			return candidate.target, nil
		}
	}

	return nil, nil //nolint:nilnil // The last page has no link.
}

// splitLinks returns the links in value, a Link header. It reports false if
// value is not a list of links.
func splitLinks(value string) ([]link, bool) {
	var links []link

	rest := strings.TrimLeft(value, linkSeparators)
	for rest != "" {
		found, after, ok := cutLink(rest)
		if !ok {
			return nil, false
		}

		links = append(links, found)
		rest = strings.TrimLeft(after, linkSeparators)
	}

	return links, true
}

// refusedLink returns the error for value, a Link header.
func refusedLink(value string) error {
	return refused(
		linkHeader, "String", value,
		`the value must be a list of links such as <https://example.com>; `+
			`rel="next"`,
		pageResponseSection,
	)
}

// cutLink splits text after its first link. It returns the link and the text
// after it. It reports false if text does not start with a link.
func cutLink(text string) (link, string, bool) {
	inside, isLink := strings.CutPrefix(text, "<")
	target, rest, isClosed := strings.Cut(inside, ">")
	parsed, err := url.Parse(target)
	parameters, after := cutUnquoted(rest, ',')

	// Only space can stand between the URL and the first semicolon.
	gap, parameters := cutUnquoted(parameters, ';')

	return link{target: parsed, parameters: parameters}, after,
		isLink && isClosed && err == nil && strings.Trim(gap, linkSpace) == ""
}

// isNext reports whether the first rel parameter in parameters has the relation
// "next". A rel parameter can hold several relations, and the case does not
// count.
func isNext(parameters string) bool {
	for parameters != "" {
		var parameter string

		parameter, parameters = cutUnquoted(parameters, ';')
		name, value, _ := strings.Cut(parameter, "=")

		if !strings.EqualFold(strings.Trim(name, linkSpace), relParameter) {
			continue
		}

		relations := strings.Fields(strings.Trim(value, linkSpace+`"`))

		return slices.ContainsFunc(relations, func(relation string) bool {
			return strings.EqualFold(relation, nextRelation)
		})
	}

	return false
}

// cutUnquoted splits text around the first separator that is not inside a
// quoted string. It returns text and an empty string if there is none.
//
//nolint:revive // confusing-results: the same results as strings.Cut.
func cutUnquoted(text string, separator rune) (string, string) {
	quoted, escaped := false, false

	for index, char := range text {
		switch {
		case escaped:
			escaped = false
		case quoted && char == '\\':
			escaped = true
		case char == '"':
			quoted = !quoted
		case !quoted && char == separator:
			return text[:index], text[index+len(string(separator)):]
		default: // Every other character belongs to the first part.
		}
	}

	return text, ""
}
