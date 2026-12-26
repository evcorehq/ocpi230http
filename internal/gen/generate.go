package gen

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

// Classes returns the Go code of the file classes_gen.go. It holds the classes
// in the list roots, and every class and type that they use.
//
// It returns an error if it cannot find the source of ocpi230types, at the
// version in go.mod, or if the source does not have the expected form.
func Classes(ctx context.Context) ([]byte, error) {
	dir, err := exec.CommandContext(
		ctx, "go", "list", "-f", "{{.Dir}}", typesModule,
	).Output()
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", typesModule, err)
	}

	return generate(os.DirFS(strings.TrimSpace(string(dir))), roots())
}

// roots returns the names of the types that Object lists.
func roots() []string {
	return []string{
		"Location", "EVSE", "Connector", "Token", "AuthorizationInfo",
		"LocationReferences", "Tariff", "Session", "ChargingPreferences",
		"ChargingPreferencesResponse", "CDR", "CancelReservation",
		"ReserveNow", "StartSession", "StopSession", "UnlockConnector",
		"CommandResponse", "CommandResult", "SetChargingProfile",
		"ActiveChargingProfile", "ChargingProfileResponse",
		"ActiveChargingProfileResult", "ChargingProfileResult",
		"ClearProfileResult", "ClientInfo", "InvoiceReconciliationRecord",
	}
}

// generate returns the Go code for the classes in names. source is the folder
// of ocpi230types.
func generate(source fs.FS, names []string) ([]byte, error) {
	found, err := find(source, names)
	if err != nil {
		return nil, err
	}

	return render(found, names)
}
