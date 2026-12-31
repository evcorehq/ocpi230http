# message

```go
import "github.com/evcorehq/ocpi230http/message"
```

Package message reads and writes complete HTTP requests and responses. It has
the part that is the same in each functional module: the headers, the media
type, the pages and the response format. The library of a module, such as
ocpilocations, has the requests themselves.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#hdr-Responses)
- [For the library of a module](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#hdr-For_the_library_of_a_module)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#hdr-Errors)

## Example

An eMSP asks a CPO for one Token.

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/evcorehq/ocpi230http"
    "github.com/evcorehq/ocpi230http/message"

    types "github.com/evcorehq/ocpi230types"
)

// tokenRequest is a request for one Token. The library of a module has a type
// like this for each of its requests.
type tokenRequest struct{ path string }

func (tokenRequest) Method() string        { return http.MethodGet }
func (tokenRequest) Body() json.RawMessage { return nil }

func (r tokenRequest) URL(endpoint types.URL) (string, error) {
    return endpoint.Value() + r.path, nil
}

func main() {
    endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tokens")
    token, _ := ocpi230http.NewCredentialsToken("example-token")
    ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
        RequestId: "request-1", CorrelationId: "correlation-1",
    })

    created, err := message.NewRequest(
        context.Background(), message.RequestFields{
            Endpoint: endpoint, Token: token,
            Request: tokenRequest{path: "/NL/TNM/012345678"},
            Headers: message.Headers{
                IDs:     ids,
                Routing: ocpi230http.Routing{To: nil, From: nil},
            },
        },
    )
    if err != nil {
        fmt.Println(err)

        return
    }

    fmt.Println(created.Method, created.URL)
    fmt.Println(created.Header.Get("Authorization"))
    fmt.Println(created.Header.Get("X-Request-ID"))
}
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/tokens/NL/TNM/012345678
Token ZXhhbXBsZS10b2tlbg==
request-1
```

## ListResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Headers` | `Headers` | Headers holds the message IDs and the parties, required. |
| `Page` | `ocpi230http.PageResponse` | Page holds the headers of the page. TotalCount and Limit are required. Next is required on every page but the last. |
| `Objects` | `[]T` | Objects holds the objects of the page. It can be empty. |
| `Timestamp` | `types.DateTime` | Timestamp is the time of the response, required. |

## ObjectResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Headers` | `Headers` | Headers holds the message IDs and the parties. |
| `Object` | `T` | Object is the object that the request names. |
| `Timestamp` | `types.DateTime` | Timestamp is the time of the response. |

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Endpoint` | `types.URL` | Endpoint is the URL of the module in the version details of the other platform. Check first that its scheme is "https": the request holds the token, and [NewRequest] accepts any scheme. |
| `Token` | `ocpi230http.CredentialsToken` | Token is the credentials token that the other platform gave. |
| `Headers` | `Headers` | Headers holds the message IDs and the parties. |
| `Request` | `Request` | Request is the request of the module. |

## Reference

| Name | What it is |
| --- | --- |
| [`ListIn`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ListIn) | ListIn returns the objects in the response to a request for a list. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#NewRequest) | NewRequest creates the complete HTTP request: the method, the URL, the headers and the body. |
| [`ObjectIn`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ObjectIn) | ObjectIn returns the object in the response to a request for one object. |
| [`ReadRequest`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ReadRequest) | ReadRequest reads an HTTP request with parse. |
| [`Headers`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#Headers) | Headers holds the headers that every request and every response of a module has, besides those of the credentials token and of a page. |
| [`ParseHeaders`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ParseHeaders) | ParseHeaders returns the headers of a request or a response. |
| [`ListResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ListResponseFields) | ListResponseFields holds the fields of the response to a request for a list. |
| [`ObjectResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ObjectResponseFields) | ObjectResponseFields holds the fields of the response to a request for one object. |
| [`Parser`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#Parser) | Parser reads a request to an interface of a module. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#Request) | Request is a request of a module. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#RequestFields) | RequestFields holds the parts of an HTTP request. |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#Response) | Response is the complete HTTP response to a request of a module. |
| [`NewListResponse`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#NewListResponse) | NewListResponse creates the response to a request for a list, with the HTTP status 200 and the OCPI status 1000. |
| [`NewObjectResponse`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#NewObjectResponse) | NewObjectResponse creates the response to a request for one object, with the HTTP status 200 and the OCPI status 1000. |
| [`ReadResponse`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ReadResponse) | ReadResponse reads the HTTP response to a request with the headers sent. |
| [`ErrNoSuccess`](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#ErrNoSuccess) | ErrNoSuccess is the error for a response that has no list or object, because its HTTP status code is not 2xx or its OCPI status code is not 1xxx. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi230http/message).
This package is part of [`ocpi230http`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[NewRequest]: https://pkg.go.dev/github.com/evcorehq/ocpi230http/message#NewRequest
