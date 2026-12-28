# cmd

```sh
go install github.com/evcorehq/ocpi230http/internal/gen/cmd@latest
```

Command cmd writes classes_gen.go in the current folder: the code that reads and
writes the JSON of the classes of ocpi230types. Package gen makes it.

"make generate" runs it at the root of the module. Run it after an update of
ocpi230types in go.mod, and commit the result.

This package is part of [`ocpi230http`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
