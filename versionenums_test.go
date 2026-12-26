//go:build !functional && !integration

package ocpi230http_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const customModule = "nltnm-tokens"

func TestParseModuleID(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParseModuleID(customModule)
	if err != nil || got.String() != customModule || got.IsKnown() {
		t.Errorf("got %q, %v, known %t", got, err, got.IsKnown())
	}

	const missing = ocpi230http.ModuleIDInvoiceReconciliation
	if !missing.IsKnown() {
		t.Errorf("%s is not known", missing)
	}

	_, err = ocpi230http.ParseModuleID("a\n")
	checkRefused(t, err, types.ErrInvalidValue)
	_, err = ocpi230http.ParseModuleID("")
	checkRefused(t, err, types.ErrEmptyValue)
}

func TestParseVersionNumber(t *testing.T) {
	t.Parallel()

	const later = "3.0"

	got, err := ocpi230http.ParseVersionNumber(later)
	if err != nil || got.String() != later || got.IsKnown() {
		t.Errorf("got %q, %v, known %t", got, err, got.IsKnown())
	}

	_, err = ocpi230http.ParseVersionNumber("\xff")
	checkRefused(t, err, types.ErrInvalidValue)
	_, err = ocpi230http.ParseVersionNumber("")
	checkRefused(t, err, types.ErrEmptyValue)
}

func TestParseInterfaceRole(t *testing.T) {
	t.Parallel()

	got, err := ocpi230http.ParseInterfaceRole("sender")
	if got.IsValid() {
		t.Errorf("%q is valid", got)
	}

	checkRefused(t, err, types.ErrInvalidValue)
	_, err = ocpi230http.ParseInterfaceRole("")
	checkRefused(t, err, types.ErrEmptyValue)
}

// checkRefused checks that err is a ValidationError that wraps want.
func checkRefused(t *testing.T, err, want error) {
	t.Helper()

	var fault *types.ValidationError
	if !errors.As(err, &fault) || !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}
