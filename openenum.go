package ocpi230http

import types "github.com/evcorehq/ocpi230types"

// parseOpenEnum returns input as the OpenEnum T. The spec lets a party use
// other values than the ones it lists, so the only rules are those of a string.
// It also refuses empty text, which names nothing.
//
//nolint:ireturn // T is a concrete enum type.
func parseOpenEnum[T ~string](input, typeName, section string) (T, error) {
	_, err := types.NewString(input)
	if err != nil || input == "" {
		return "", refused(
			"", typeName, input, "only printable UTF-8 is allowed, and at "+
				"least one character", section,
		)
	}

	return T(input), nil
}
