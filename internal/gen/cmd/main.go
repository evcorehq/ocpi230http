// Command cmd writes classes_gen.go in the current folder: the code that reads
// and writes the JSON of the classes of ocpi230types. Package gen makes it.
//
// "make generate" runs it at the root of the module. Run it after an update of
// ocpi230types in go.mod, and commit the result.
package main

import (
	"context"
	"log"
	"os"

	"github.com/evcorehq/ocpi230http/internal/gen"
)

const (
	outputFile = "classes_gen.go"
	outputMode = 0o600
)

func main() {
	code, err := gen.Classes(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(outputFile, code, outputMode)
	if err != nil {
		log.Fatal(err)
	}
}
