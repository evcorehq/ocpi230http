# ocpi230http

[![CI](https://github.com/evcorehq/ocpi230http/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi230http/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi230http.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi230http)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi230http?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi230http` reads and writes the HTTP messages of OCPI 2.3.0 Edition 2 in Go.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The library turns headers and JSON into checked Go values, and back. It opens no
connection: use it with any HTTP client or server.

The [plan](docs/plans/transport-library.md) lists the work. [doc.go](doc.go)
describes what exists today: the `Authorization` header, the
message IDs, the routing headers, the status codes, the
pagination, the response format, Versions, Credentials, the JSON of every
other module, and PATCH.

| It will | It never does, and where that lives |
| --- | --- |
| Read and write the headers, the pagination, the response format and the status codes | Send or serve HTTP: the program that uses it |
| Read and write the parts of a request that all modules share, in [request](request/README.md) |  |
| Read and write complete HTTP requests and responses, in [message](message/README.md) |  |
| Define Versions and Credentials | Define the objects of the other modules: [ocpi230types](https://github.com/evcorehq/ocpi230types) |
| Read and write the JSON of every object, and apply a PATCH to it | Know the requests of one module: the library of that module, such as [ocpilocations](https://github.com/evcorehq/ocpilocations) |

The spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), at
the tag `v2.3.0-ed2`.

## Requirements

- Go 1.26 or later.

## Dependencies

| Module | Reason |
| --- | --- |
| [ocpi230types](https://github.com/evcorehq/ocpi230types) | The objects that the JSON code reads and writes. Its errors are the errors of this library |

Everything else is the Go standard library.

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

The files in `testdata/spec` are unchanged copies of the OCPI specification,
copyright EVRoaming Foundation, under
[their own license](testdata/spec/SOURCE.md).
