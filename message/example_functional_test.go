//go:build !unit && !integration

package message_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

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

// An eMSP asks a CPO for one Token.
func ExampleNewRequest() {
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
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tokens/NL/TNM/012345678
	// Token ZXhhbXBsZS10b2tlbg==
	// request-1
}

// The library of a module reads a request with its own parser. http.StripPrefix
// removes the path of the endpoint URL.
func ExampleReadRequest() {
	parse := func(
		_, path string, _ url.Values, _ json.RawMessage,
	) (tokenRequest, error) {
		return tokenRequest{path: path}, nil
	}

	handler := http.StripPrefix("/ocpi/2.3.0/tokens", http.HandlerFunc(
		func(_ http.ResponseWriter, received *http.Request) {
			request, err := message.ReadRequest(
				received, parse, http.MethodPost,
			)
			fmt.Println(request.path, err)
		},
	))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(
		context.Background(), http.MethodGet,
		"/ocpi/2.3.0/tokens/NL/TNM/012345678", nil,
	))
	// Output:
	// /NL/TNM/012345678 <nil>
}

// A CPO answers with a page of its Tariffs, and the eMSP reads it. An eMSP
// that gets a second page follows the link in Page.Next.
func ExampleReadResponse() {
	const maxObjects = 50

	timestamp, _ := types.NewDateTime("2019-06-24T13:00:00Z")
	ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: "request-1", CorrelationId: "correlation-1",
	})
	sent := message.Headers{
		IDs: ids, Routing: ocpi230http.Routing{To: nil, From: nil},
	}
	tariffs := []types.Tariff{}
	total, limit := len(tariffs), maxObjects

	fields := message.ListResponseFields[types.Tariff]{
		Headers: sent.Reply(), Objects: tariffs, Timestamp: timestamp,
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: &total, Limit: &limit,
		},
	}

	response, err := message.NewListResponse(fields)
	if err != nil {
		fmt.Println(err)

		return
	}

	recorder := httptest.NewRecorder()

	err = response.Write(recorder)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(recorder.Code, recorder.Body)

	read, err := message.ReadResponse(recorder.Result(), sent)
	if err != nil {
		fmt.Println(err)

		return
	}

	found, err := message.ListIn[types.Tariff](read)
	fmt.Println(len(found), *read.Page.TotalCount, err)
	// Output:
	// 200 {"data":[],"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}
	// 0 0 <nil>
}

// An eMSP answers a PUT of a new Tariff. The spec does not name data for it.
func ExampleResponse_Write() {
	timestamp, _ := types.NewDateTime("2019-06-24T13:00:00Z")

	received := httptest.NewRequestWithContext(
		context.Background(), http.MethodPut, "/BE/BEC/12", nil,
	)
	received.Header.Set("X-Request-ID", "request-1")
	received.Header.Set("X-Correlation-ID", "correlation-1")

	headers, err := message.ParseHeaders(received.Header)
	if err != nil {
		fmt.Println(err)

		return
	}

	recorder := httptest.NewRecorder()

	err = message.Response{
		HTTPStatus: http.StatusCreated, Headers: headers.Reply(),
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Location: nil,
		Body: ocpi230http.Response{
			Data: nil, StatusCode: ocpi230http.StatusCodeSuccess,
			StatusMessage: nil, Timestamp: timestamp, Unknown: nil,
		},
	}.Write(recorder)
	fmt.Println(recorder.Code, recorder.Header().Get("X-Request-ID"), err)
	// Output:
	// 201 request-1 <nil>
}

// A CPO sent a PUT to an eMSP, which refuses it. The response has no data.
func ExampleResponse_CheckSuccess() {
	response := message.Response{
		HTTPStatus: http.StatusOK,
		Headers: message.Headers{
			IDs:     ocpi230http.MessageIDs{},
			Routing: ocpi230http.Routing{To: nil, From: nil},
		},
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Location: nil,
		Body: ocpi230http.Response{
			Data:          nil,
			StatusCode:    ocpi230http.StatusCodeInvalidParameters,
			StatusMessage: nil, Timestamp: types.DateTime{}, Unknown: nil,
		},
	}

	err := response.CheckSuccess()
	fmt.Println(errors.Is(err, message.ErrNoSuccess))
	fmt.Println(err)
	// Output:
	// true
	// the response does not report success: HTTP 200, OCPI 2001
}
