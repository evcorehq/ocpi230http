// Package request holds the code that the libraries of the functional modules
// share, such as ocpilocations. It reads and writes the parts of a request that
// have the same form in each module, and compares the URL with the body.
//
// A program that only sends or answers requests does not need this package: the
// library of the module calls it.
//
// # The URL
//
// [URL] joins an endpoint URL, the segments that name an object and a query.
// [Segments] splits a path again, and [Read] reads one segment. [ReadQuery]
// reads an optional parameter of a query. A [Parameter] has the name and the
// type that the tables of the spec give it, so that each error names it.
// [Require] refuses a parameter without a value.
//
// # The owner
//
// The URL of a Client Owned Object starts with an [Owner]: its country code and
// its party ID. [ReadOwner] reads them.
//
// # The body
//
// [Match] compares an identifier in a body with the one in the URL, and
// [Owner.Match] does so for the owner. The body of a PATCH can leave out its
// identifiers. [MatchField] and [Owner.MatchFields] compare those that it has.
//
// # Errors
//
// Every fault is a *types.ValidationError of ocpi230types, which names the
// parameter or the field. Its text never holds the refused value. A function
// that finds more than one fault joins them.
package request
