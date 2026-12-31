# Plan: the OCPI 2.3.0 transport library

- Status: Accepted
- Date: 2026-12-26

**Goal:** read and write everything that OCPI 2.3.0 Edition 2 puts around and
inside an HTTP message: the headers, the pagination, the response format, the
status codes, the JSON of each object, Versions and Credentials.

**Why now:** milestone M2 of the engine needs it for the credentials
handshake. The first release holds only what M2 and the gateway (M3) need, so
neither waits for the rest.

**Exit gate:** the library reads every official example of a class it knows,
writes it back, and gets the same JSON values. The known bad examples are
refused. A test finds every field of the spec's tables in the JSON code.

**Source:** [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), tag
`v2.3.0-ed2`, commit `32a74ae`: the chapters Transport and format, Status
codes, Versions and Credentials, and the cardinality table of Terminology.

## Decisions

The maintainer confirmed P1 to P6 on 2026-12-26. Decided before: the JSON code
lives here, not in `ocpi230types`, and so do the classes of Versions and
Credentials
([plan of the types library](https://github.com/evcorehq/ocpi230types/blob/main/docs/plans/types-library.md),
P1 and P5).

| # | Question | Decision | Reason |
| --- | --- | --- | --- |
| P1 | Does the library send or serve HTTP? | No. It turns headers and bytes into checked values and back. It uses `net/http` only for `http.Header`, except in the package `message`: see [Complete messages](#complete-messages) | The gateway, the core and the SDK each have their own client and server. `ocpp21j` has no network code either |
| P2 | JSON fields that the spec does not name | Accept them, and return them next to the object with their path and value. Never write them | The spec forbids refusing them. The caller can store or log them. Dropping them in silence would hide data loss |
| P3 | How the JSON code is made | A generator, committed in this repository. CI fails when its output is out of date. Version 0.1.0 needs only `BusinessDetails` and `Image`, so those are written by hand first | See [Approaches](#approaches) |
| P4 | A list with some bad objects | Return the good objects, and one error for each bad one with its index | The spec: the client "should at least process the correct OCPI objects" |
| P5 | The `Authorization` header | Write Base64, as the spec says. Read only Base64, but drop one line feed at the end of the decoded token | Both examples in the spec encode a line feed after the token. A token cannot contain one, so nothing is lost. Tokens without Base64 wait for M6 |
| P6 | Generated code and the limit of 500 lines | Generated files do not count | The 55 classes make about 2,000 generated lines (an estimate). The reviewer reads the generator and its tests |

### Complete messages

Added on 2026-12-31. The library of a module reads and writes complete HTTP
messages
([ADR 0013](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0013-two-repositories-per-module.md)).
The headers, the media type and the response format around them are the same in
each module. So the package `message` holds that code once. It uses the types
`http.Request`, `http.Response` and `http.ResponseWriter`, and still opens no
connection.

## Scope

| Part | Holds |
| --- | --- |
| Authorization | The `Token` scheme, both ways |
| Message IDs | `X-Request-ID` and `X-Correlation-ID` |
| Message routing | The four `OCPI-to-*` and `OCPI-from-*` headers |
| Pagination | The four query parameters, `Link`, `X-Total-Count` and `X-Limit` |
| Response format | `data`, `status_code`, `status_message`, `timestamp` |
| Status codes | The 14 codes of the spec, and the custom ranges |
| Versions | `Version`, `VersionDetails`, `Endpoint`, `InterfaceRole`, `ModuleID`, `VersionNumber` |
| Credentials | `Credentials`, `CredentialsRole` |
| JSON | Every class of `ocpi230types`, as each release of it comes out |

Not in this library:

- the requests and the responses of one module: its library, such as
  `ocpilocations`. The URL code that these libraries share, and PATCH, came here
  on 2026-12-31
  ([ADR 0013](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0013-two-repositories-per-module.md));
- clients, servers, TLS, retries, limits on the size of a body: the gateway,
  the core and the SDK;
- the registration steps, the storage of tokens and the choice of a version:
  the core;
- the `Evcore-*` headers: `ocpicontract`;
- OCPI 2.2.1 and 2.1.1: their own libraries.

## Approaches

How to turn JSON into the classes of `ocpi230types`, which have no exported
fields and only exist through a constructor:

| | Approach | For | Against |
| --- | --- | --- | --- |
| A | Generated code that reads each field and calls the constructor, as in `ocpp21j` | Reports every bad field with its path. Sees missing and unknown fields. A compiler error when a type changes | A generator to maintain. Slower than one pass over the text |
| B | One reader that finds the fields and constructors with `reflect` | Little code | A mismatch shows up at run time. Each constructor still needs an entry in a table |
| C | Structs with JSON tags, read by `encoding/json`, then given to the constructors | The fastest to write | `encoding/json` reports one type error per call, takes `STATUS_CODE` for `status_code`, and drops unknown fields in silence, which rules out P2 |

**Decision: A.** `ocpp21j` uses it for 181 payloads. Two differences:

- The generator of `ocpp21j` is not in its repository. Here it is, because
  `ocpi230types` still grows by two releases.
- It needs only the source of `ocpi230types`. The types plan fixes that
  `supplier_name` is `SupplierName`, that a pointer is `?` and that a slice is
  `*` or `+`. The comment of each field gives the name in the JSON text and
  tells `*` from `+`, so the generator reads both and stops if they disagree.

`encoding/json/v2` could read in one pass, but it is not available in Go 1.26,
the minimum version of the engine. The choice of package stays inside the
library, so it can change later without a change to the API.

## Design

The names below are the proposal for the API. Each pull request can adjust
them.

### Reading and writing a response

```go
response, err := ocpi230http.ParseResponse(body)       // the response format
result, err := ocpi230http.Decode[types.Location](response.Data)
result.Value                                           // types.Location
result.Unknown                                         // []UnknownField

items, err := ocpi230http.DecodeList[types.Location](response.Data)
items[3].Err                                           // the faults of item 3

data, err := ocpi230http.Encode(location)
data, err := ocpi230http.EncodeList(locations)
```

- `Response` keeps `data` as raw JSON, because its type depends on the request.
- `Decode` also reads request bodies: the same objects travel both ways.
- `DecodeList` returns an error of its own only when `data` is not a list.

### How a field is read

The rules come from "Cardinality" in Terminology. They differ from OCPP, where
an empty optional field is an error.

| Cardinality | Accepted as empty | Written when empty |
| --- | --- | --- |
| `1` | Nothing: missing and `null` are errors | Always has a value |
| `?` | Missing or `null` | Left out |
| `*` | Missing, `null` or `[]` | Left out |
| `+` | Nothing: at least one item | Always has a value |

- Names match exactly: `STATUS_CODE` is an unknown field.
- A `number` goes from the text of the JSON to `types.Number`, never through a
  `float64`.
- The text must be valid UTF-8.

### Errors

There is no new error type. Every fault is a `*types.ValidationError`, with the
path from the top of the object, such as `evses[0].connectors[1].id`. All
faults come back at once.

The spec asks for a different answer in two cases, so a caller must be able to
tell them apart:

| Case | Error | Answer that the spec asks for |
| --- | --- | --- |
| The body is not valid JSON | Wraps `ErrInvalidJSON` | HTTP 400 |
| The JSON is valid, the object is not | `*types.ValidationError` | OCPI status 2001, and no HTTP error |

The library reports. The caller answers.

### Headers

```go
token, err := ocpi230http.ParseAuthorization(header)   // CredentialsToken
ids, err := ocpi230http.ParseMessageIDs(header)
routing, err := ocpi230http.ParseRouting(header)       // To and From, each optional
page, err := ocpi230http.ParsePageRequest(query)       // date_from, date_to, offset, limit
next, err := ocpi230http.ParsePageResponse(header)     // Next, TotalCount, Limit
```

Each value has a `Write` method for the other direction.

- **Routing:** a country code without its party ID is an error. Both missing is
  not: the spec allows it for an Open Routing Request. Whether a module needs
  the headers is a question for the caller.
- **Next page:** a function builds the `next` URL from the URL of the request
  and keeps its filters, as the spec requires.
- **Reading a page:** `X-Total-Count` and `X-Limit` are pointers, `nil` when the
  other platform forgot them. A client can still follow `Link`. A value that is
  not a number is an error.

### Tokens are secrets

`CredentialsToken` is a type of its own. `String`, `GoString` and `LogValue`
return its length, not its text. Only `Value` returns the text. An error about
a token leaves `ValidationError.Value` empty.

### Rules between fields

| Class | Rule |
| --- | --- |
| `Credentials` | At least one role. Each `role`, `party_id` and `country_code` together only once. `hub_party_id` has exactly 5 characters |
| `VersionDetails` | At least one endpoint |
| `CredentialsToken` | 1 to 64 characters, from U+0021 to U+007E |

## Known gaps

When the spec contradicts itself or is silent, the library enforces nothing and
records the gap in the godoc, unless the table says otherwise.

| Gap | What the library does |
| --- | --- |
| The two example tokens of "Authorization header" decode to a text with a line feed at the end | P5 |
| A token "should only contain" printable characters without spaces. It does not say "shall" | Refuses the others. This is stricter than the text, and P5 relies on it |
| The table of `ModuleID` leaves out `invoicereconciliation`, which its own chapter names | A constant for it. `ModuleID` is an OpenEnum, so any value is read |
| No form or length for the two message IDs. A UUID is only advised | Refuses only an empty one |
| "Every response SHALL contain" the message IDs, but nothing says what to do without them | An error. The caller decides if it matters |
| Nothing says what a negative `offset` or `limit` means | Refuses it |
| The same name twice in one JSON object | The last one counts, as in `encoding/json` |
| Some requests do not define `data` | `Response` accepts any value, or none, as the spec advises |

The first and the third are worth an issue on `ocpi/ocpi`, for the maintainer
to open.

## Inputs that need a test

1. `fmt.Sprintf` of a `Credentials` with `%v`, `%+v` and `%#v`, and `slog`,
   never show the token.
2. A `Link` header with several links, or with `rel` before other parameters,
   gives the one with `rel="next"`.
3. A `next` link to another host is returned as it is. The godoc warns the
   caller not to send the token there.
4. A response with `status_code` 2001 and any `data` parses. So does a custom
   code such as 1950.
5. A filter with a `+` or a `:` survives in the `next` URL.
6. An unknown field inside a nested object is reported with its full path.
7. A scheme written `token` is read, because HTTP schemes ignore case.

## Speed

Two paths run on every request or carry a lot of data, so they are the named
hot paths of [the testing policy](https://github.com/evcorehq/ocpicontract/blob/main/docs/testing.md):

| Benchmark | Input | From |
| --- | --- | --- |
| `BenchmarkParseAuthorization` | The example of the spec | v0.1.0 |
| `BenchmarkResponse` | Version details | v0.1.0 |
| `BenchmarkLocation` | `location_example.json`, 2.5 KB, read and written | v0.2.0 |
| `BenchmarkLocationPage` | 100 of them, read | v0.2.0 |

`ocpp21j`, with the same approach, reads 7 to 13 MB/s in its own benchmarks on
a 2.1 GHz Xeon. Task 11 measured this library on the same kind of machine: a
page of 100 Locations takes 10 ms, or 19 MB/s. The limit was 50 ms, so the reader
stays as it is.

## Constraints

- Go 1.26. The only dependency is `ocpi230types`.
- Unit and functional tests only: there is no database and no network. The
  coverage floor is 90%.
- Tests come first: write the test, watch it fail, then write the code.
- Each parser of a header or a body has a fuzz target.
- Each pull request has at most 500 changed lines and is squash merged.
  Exceptions: the shared tooling, the copies of the spec, and generated files
  (P6).

## Tasks

Each task ends with `make check`, the godoc, `doc.go`, the README and a line in
`CHANGELOG.md`. A task larger than 500 lines becomes several pull requests.

### Release v0.1.0: what M2 and M3 need

- [x] **1. Tooling.** Copy the shared files from `ocpi230types`, with the MIT
  license. Write the README and AGENTS.md.
  Check: `make check` passes on an empty package.
- [x] **2. Spec copies.** The four chapters, Terminology and their examples, in
  `testdata/spec`, unchanged, with the copyright notice.
- [x] **3. Tokens and `Authorization`.**
  Tests: both examples of the spec; no Base64; two spaces; 65 characters; no
  way of printing shows the token. Fuzz.
- [x] **4. Message IDs and routing headers.**
  Tests: each header missing; half a pair; a header that is present twice.
  Fuzz.
- [x] **5. Status codes and pagination.**
  Tests: the examples of the spec; inputs 2, 3 and 5 above. Fuzz.
- [x] **6. JSON reader and writer.** The functions for each cardinality and each
  base type, and `UnknownField`.
  Tests: the table of [How a field is read](#how-a-field-is-read); all faults at
  once.
- [x] **7. Response format.** `Response`, `ParseResponse`, `ErrInvalidJSON`,
  `Decode`, `DecodeList` and `Encode`. Fuzz.
- [x] **8. Versions.** The three classes and three enums, with their JSON.
- [x] **9. Credentials.** The two classes, with the JSON of `BusinessDetails`
  and `Image`. Run the four examples.

### Release v0.2.0: Locations, for M4

- [x] **10. Generator.** It reads the source with `go/doc` and writes the JSON
  code. `make generate` runs it, and a test checks that nothing changes. It
  replaces the two classes written by hand in task 9.
- [x] **11. Types chapter and Locations.** Run every Location example. Add the
  two benchmarks.

### Release v0.3.0: the other modules

- [x] **12.** Tokens, Tariffs, Sessions, CDRs, Commands, Charging Profiles, Hub
  Client Info and Invoice Reconciliation, each when `ocpi230types` has it.
- [x] **13. Exit gate.** Every example of the spec, and every field of its
  tables. The names and the cardinalities of all 323 fields in the 55 classes
  are those of the tables.

Expect about 20 pull requests: 11 for v0.1.0, 5 for v0.2.0 and 4 for v0.3.0.

v1.0.0 follows when M4 has used the library between two engines. The
maintainer signs each release tag.

## What this needs from `ocpi230types`

| When | What |
| --- | --- |
| Task 3 | Its main branch, which already has the types for v0.1.0. Until the tag exists, `go.mod` names a commit |
| Release v0.1.0 | Its tag v0.1.0, which the maintainer makes |
| Task 11 | Its Locations. `go.mod` names v0.3.0, which also has the classes of task 12 |
