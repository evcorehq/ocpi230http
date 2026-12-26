//go:build !unit && !integration

package ocpi230http_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

// TestCompleteObjects reads each object with every field of its class, and of
// each class inside it.
func TestCompleteObjects(t *testing.T) {
	t.Parallel()

	checkComplete[types.Location](t, "Location")
	checkComplete[types.AuthorizationInfo](t, "AuthorizationInfo")
	checkComplete[types.LocationReferences](t, "LocationReferences")
	checkComplete[types.Tariff](t, "Tariff")
	checkComplete[types.Session](t, "Session")
	checkComplete[types.ChargingPreferences](t, "ChargingPreferences")
	checkComplete[types.CDR](t, "CDR")
	checkComplete[types.CancelReservation](t, "CancelReservation")
	checkComplete[types.ReserveNow](t, "ReserveNow")
	checkComplete[types.StartSession](t, "StartSession")
	checkComplete[types.StopSession](t, "StopSession")
	checkComplete[types.UnlockConnector](t, "UnlockConnector")
	checkComplete[types.CommandResponse](t, "CommandResponse")
	checkComplete[types.CommandResult](t, "CommandResult")
	checkComplete[types.SetChargingProfile](t, "SetChargingProfile")
	checkComplete[types.ActiveChargingProfile](t, "ActiveChargingProfile")
	checkComplete[types.ChargingProfileResponse](t, "ChargingProfileResponse")
	checkComplete[types.ActiveChargingProfileResult](
		t, "ActiveChargingProfileResult",
	)
	checkComplete[types.ChargingProfileResult](t, "ChargingProfileResult")
	checkComplete[types.ClearProfileResult](t, "ClearProfileResult")
	checkComplete[types.ClientInfo](t, "ClientInfo")
	checkComplete[types.InvoiceReconciliationRecord](
		t, "InvoiceReconciliationRecord",
	)
}

// TestCompleteObjects_InsideOthers reads the objects that have no file of their
// own, because another object holds them.
func TestCompleteObjects_InsideOthers(t *testing.T) {
	t.Parallel()

	evse := firstOf(t, fieldsOfJSON(t, completeObject(t, "Location"))["evses"])
	checkObject[types.EVSE](t, "EVSE", evse)

	connector := firstOf(t, fieldsOfJSON(t, evse)["connectors"])
	checkObject[types.Connector](t, "Connector", connector)

	authorization := fieldsOfJSON(t, completeObject(t, "AuthorizationInfo"))
	checkObject[types.Token](t, "Token", authorization["token"])

	checkObject[types.ChargingPreferencesResponse](
		t, "ChargingPreferencesResponse", []byte(`"ACCEPTED"`),
	)
}

// checkComplete checks that Encode writes every field of the complete object
// name that Decode reads. Then it gives each field and each item, at any depth,
// a value that no type accepts, and checks that the error names its path.
func checkComplete[T ocpi230http.Object](t *testing.T, name string) {
	t.Helper()

	data := completeObject(t, name)
	checkObject[T](t, name, data)

	var object any

	err := json.Unmarshal(data, &object)
	if err != nil {
		t.Fatal(err)
	}

	_, err = ocpi230http.Decode[T]([]byte("1"))
	if err == nil {
		t.Errorf("%s: a number is accepted", name)
	}

	breakValues(object, "", func(path string) {
		broken, marshalErr := json.Marshal(object)
		_, err := ocpi230http.Decode[T](broken)

		var fault *types.ValidationError

		// The wrong value is a list, so a list field refuses its first item.
		if marshalErr != nil || !errors.As(err, &fault) ||
			fault.Field != path && fault.Field != path+"[0]" {
			t.Errorf("%s: %s: got %v, %v", name, path, err, marshalErr)
		}
	})
}

// breakValues gives each field and item inside value, the JSON value at path, a
// wrong value and calls check with its path. It puts the right value back after
// each call.
func breakValues(value any, path string, check func(path string)) {
	wrong := [][]int{nil}

	switch value := value.(type) {
	case []any:
		for index, right := range value {
			inside := fmt.Sprintf("%s[%d]", path, index)
			value[index] = wrong

			check(inside)

			value[index] = right
			breakValues(right, inside, check)
		}
	case map[string]any:
		for name, right := range value {
			inside := strings.TrimPrefix(path+"."+name, ".")
			value[name] = wrong

			check(inside)

			value[name] = right
			breakValues(right, inside, check)
		}
	default: // Any other value holds no values.
	}
}

// completeObject returns the JSON text of the complete object name.
func completeObject(t *testing.T, name string) json.RawMessage {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS("testdata/complete"), name+".json")
	if err != nil {
		t.Fatal(err)
	}

	return data
}

// firstOf returns the first item of data, a JSON array.
func firstOf(t *testing.T, data []byte) json.RawMessage {
	t.Helper()

	var items []json.RawMessage

	err := json.Unmarshal(data, &items)
	if err != nil {
		t.Fatal(err)
	}

	for _, item := range items {
		return item
	}

	t.Fatal("the list is empty")

	return nil
}
