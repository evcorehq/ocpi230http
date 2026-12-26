// Command cmd writes classes_gen.go in the current folder. "make generate" runs
// it.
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
