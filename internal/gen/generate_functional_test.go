//go:build !unit && !integration

package gen_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/evcorehq/ocpi230http/internal/gen"
)

// TestClasses_FileIsUpToDate generates the code again and compares it with the
// file in the repository.
func TestClasses_FileIsUpToDate(t *testing.T) {
	t.Parallel()

	want, err := gen.Classes(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile("../../classes_gen.go")
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("run make generate: the file is out of date, %v", err)
	}
}
