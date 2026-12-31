# request

```go
import "github.com/evcorehq/ocpi230http/request"
```

Package request holds the code that the libraries of the functional modules
share, such as ocpilocations. It reads and writes the parts of a request that
have the same form in each module, and compares the URL with the body.

A program that only sends or answers requests does not need this package: the
library of the module calls it.

The package reference also explains:

- [The URL](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#hdr-The_URL)
- [The owner](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#hdr-The_owner)
- [The body](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#hdr-The_body)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#hdr-Errors)

## Example

The path is the part of the URL after the endpoint URL.

```go
const section = "Tariffs, Receiver Interface, GET Method"

segments := request.Segments("/BE/BEC/12%2FA")

owner, err := request.ReadOwner(section, segments)
fmt.Println(owner.CountryCode, owner.PartyId, err)

tariffId, err := request.Read(section, request.Parameter{
    Name: "tariff_id", Type: "CiString(36)",
    Value: segments[request.OwnerSegments],
}, types.NewCiString36)
fmt.Println(tariffId, err)
```

Output:

```text
BE BEC <nil>
12/A <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`CloneUnknown`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#CloneUnknown) | CloneUnknown returns a copy of the fields that shares no bytes with them. |
| [`Match`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Match) | Match returns a \*types.ValidationError that wraps types.ErrInvalidValue if inBody is not the same as inURL, ignoring case. |
| [`MatchField`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#MatchField) | MatchField returns an error if the field has a value that is not the same as inURL. |
| [`Read`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Read) | Read returns the value of a segment of a path, created with create. |
| [`ReadQuery`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#ReadQuery) | ReadQuery returns the value of an optional parameter of a query, created with create, or the zero value if the query does not have it. |
| [`Require`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Require) | Require returns an error that joins one \*types.ValidationError for each parameter without a value, which wraps types.ErrEmptyValue. |
| [`Segments`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Segments) | Segments returns the segments of path, the escaped part of a URL after the endpoint URL. |
| [`URL`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#URL) | URL returns the URL of a request: the endpoint URL, then each segment, then the query. |
| [`Field`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Field) | Field is a field of a JSON object, as the tables of the spec list it. |
| [`Fields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Fields) | Fields is the body of a PATCH request, as ocpi230http.Patch gives it. |
| [`Owner`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Owner) | Owner is the party that owns a Client Owned Object. |
| [`ReadOwner`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#ReadOwner) | ReadOwner returns the owner in the first OwnerSegments segments of a path. |
| [`Parameter`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Parameter) | Parameter is a parameter of a request, as the tables of the spec list it. |
| [`RawFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#RawFields) | RawFields holds the fields of a body that ocpi230http.NewPatch refuses. |
| [`RefusedFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#RefusedFields) | RefusedFields returns the fields of a body that ocpi230http.NewPatch refused only for its last_updated, so that the other faults come back too. |
| [`Text`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#Text) | Text is a type of ocpi230types that holds text and ignores case, such as types.CiString36. |
| [`OwnerSegments`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request#OwnerSegments) | OwnerSegments is the number of segments that name the owner in a URL. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230http/request).
This package is part of [`ocpi230http`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
