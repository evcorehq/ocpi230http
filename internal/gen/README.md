# gen

```go
import "github.com/evcorehq/ocpi230http/internal/gen"
```

Only this module can import this package.

Package gen generates the functions that read and write the JSON of the classes
of ocpi230types.

Everything comes from the source of ocpi230types, which describes each field in
the same way:

```text
// PostalCode is postal_code, string(10), optional: "..."
PostalCode *String10
```

The Go type gives the cardinality 1 or "?". The comment gives the name in the
JSON text, and tells a list that can be empty from one that cannot. The
generator stops if a comment does not follow this form.

## Reference

| Name | What it is |
| --- | --- |
| [`Classes`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/internal/gen#Classes) | Classes returns the Go code of the file classes_gen.go. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230http/internal/gen).
This package is part of [`ocpi230http`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
