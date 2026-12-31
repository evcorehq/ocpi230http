// Package message reads and writes complete HTTP requests and responses. It has
// the part that is the same in each functional module: the headers, the media
// type, the pages and the response format. The library of a module, such as
// ocpilocations, has the requests themselves.
//
// It opens no connection. Use it with any HTTP client or server.
//
// # Sending a request
//
// Create a [Request] with the library of the module. [NewRequest] joins it with
// the endpoint URL, from the version details of the other platform, the
// credentials token and the [Headers]. Send the result with any http.Client.
// Check first that the endpoint URL has the scheme "https", because the request
// holds the token.
//
// # Receiving a request
//
// Check the token of ocpi230http.ParseAuthorization first, and read the headers
// with [ParseHeaders]. Then the library of the module reads the rest. These
// steps are separate, because each fault needs another answer.
//
// # Responses
//
// [NewListResponse] and [NewObjectResponse] create the responses with data. A
// response without data, such as the one to a PUT or to a request with a fault,
// has no function: create a [Response] from its fields. [Headers.Reply] gives
// its headers, and [Response.Write] writes it.
//
// [ReadResponse] reads a response. [ListIn] and [ObjectIn] return its data, or
// [ErrNoSuccess]. For a response without data, call [Response.CheckSuccess].
//
// # For the library of a module
//
// [ReadRequest] reads the body, if the method has one on that interface, and
// calls the parser of the module.
//
// # Errors
//
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault in a message is a *types.ValidationError, and all faults come back at
// once. The error of a body that cannot be read, such as an
// *http.MaxBytesError, comes alone, because without the body nothing else is
// checked. ocpi230http.ErrUnknownRequest and ocpi230http.ErrMethodNotAllowed
// come alone too: the module does not define the request, so its other faults
// mean nothing.
package message
