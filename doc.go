// Package ocpi230http reads and writes what OCPI 2.3.0 Edition 2 puts around
// and inside an HTTP message: the headers, the pagination, the response format,
// the status codes, the JSON of each object, Versions and Credentials.
//
// The package is in development. The plan in docs/plans/transport-library.md
// lists the work.
//
// # Tokens
//
// A [CredentialsToken] is the secret that names the platform that calls.
// [ParseAuthorization] reads it from a request, and
// [CredentialsToken.WriteAuthorization] writes it. Only
// [CredentialsToken.Value] returns the text: printing or logging a token gives
// its length.
//
// # Message IDs
//
// [ParseMessageIDs] reads the two IDs that every request and response has, and
// [MessageIDs.Write] writes them. A response repeats the IDs of its request.
//
// # Message routing
//
// [ParseRouting] reads the four OCPI-to and OCPI-from headers as two [Party]
// values, and [Routing.Write] writes them. A pair that is missing is nil.
//
// # Status codes
//
// A [StatusCode] is the OCPI result of a request, for example
// [StatusCodeSuccess]. It is not the HTTP status code. [NewStatusCode] also
// accepts the custom codes of each range.
//
// # Pages
//
// [ParsePageRequest] reads the dates, the offset and the limit of a GET request
// for a list. [PageRequest.NextURL] gives the URL of the next page.
// [ParsePageResponse] reads the link to that page and the two counts from the
// response, and [PageResponse.Write] writes them.
//
// # Responses
//
// [ParseResponse] reads the response format, the body of every response, and
// [Response.JSON] writes it. Data holds the object or the list as JSON text. A
// field that the spec does not name is no error: it comes back as an
// [UnknownField].
//
// # Objects
//
// [Decode] reads the JSON of one object, and reports every fault with the path
// to its field. [DecodeList] reads a list, and keeps the good items when others
// have faults. [Encode] and [EncodeList] write them, and refuse what Decode
// would refuse. [Object] lists the classes.
//
// # Versions
//
// [ModuleID] and [VersionNumber] are open: they accept a value that the spec
// does not list, and IsKnown tells it apart. [InterfaceRole] is closed.
//
// The version information endpoint returns a list of [Version], and the version
// details endpoint returns one [VersionDetails].
//
// # Credentials
//
// [Credentials] is what a platform sends to register, with a [CredentialsRole]
// for each role of each party. Printing it does not show the token, but the
// text that [Encode] returns holds it.
//
// # Other modules
//
// The classes of the other modules come from ocpi230types, such as
// [types.Location], [types.CDR] and [types.StartSession]. [Object] lists each
// class that a request or a response can hold, so [types.EVSE] is in the list
// and [types.EnergyMix] is not. A PATCH request holds only the fields that
// change, so it is not an Object.
//
// # PATCH
//
// A [Patch] holds the fields of an object that change. [NewPatch] reads it, and
// [Patch.Apply] puts it on the stored object and checks the result as a whole.
// [Patchable] lists the classes.
//
// # Complete messages
//
// The package message joins these parts into complete HTTP requests and
// responses.
//
// # For the library of a module
//
// The package request has the code that the libraries of the modules share,
// such as the URL of a request.
//
// # Errors
//
// A function returns a [*types.ValidationError] of ocpi230types for a value
// that breaks a rule. It names the header or the field, the rule and the
// section of the spec. The error text gives the length of the refused value,
// never the value. A body that is not valid JSON gives [ErrInvalidJSON],
// because it needs another answer. The libraries of the modules return
// [ErrUnknownRequest] or [ErrMethodNotAllowed] for a path or a method that the
// interface of their module does not define.
package ocpi230http
