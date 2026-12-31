//go:build !unit && !integration

package ocpi230_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

// An eMSP asks a CPO for one Location.
func ExampleNewHTTPRequest() {
	locationId, _ := types.NewCiString36("LOC1")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")
	token, _ := ocpi230http.NewCredentialsToken("example-token")
	ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: "request-1", CorrelationId: "correlation-1",
	})

	request, err := ocpi230.NewGetObject(ocpi230.GetObjectFields{
		LocationId: locationId, EvseUid: nil, ConnectorId: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	created, err := ocpi230.NewHTTPRequest(
		context.Background(), ocpi230.HTTPRequestFields{
			Endpoint: endpoint, Token: token, Request: request,
			Headers: ocpi230.Headers{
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
	// GET https://www.server.com/ocpi/2.3.0/locations/LOC1
	// Token ZXhhbXBsZS10b2tlbg==
	// request-1
}

// An eMSP reads the requests of a CPO. http.StripPrefix removes the path of the
// endpoint URL.
func ExampleReadReceiverRequest() {
	const maxBody = 1 << 20

	handler := http.StripPrefix("/ocpi/2.3.0/locations", http.HandlerFunc(
		func(writer http.ResponseWriter, received *http.Request) {
			received.Body = http.MaxBytesReader(writer, received.Body, maxBody)

			request, err := ocpi230.ReadReceiverRequest(received)
			if err != nil {
				fmt.Println(err)

				return
			}

			if request, ok := request.(ocpi230.PatchEVSE); ok {
				fmt.Printf("%s: %s\n", request.EvseUid(), request.Body())
			}
		},
	))

	received := httptest.NewRequestWithContext(
		context.Background(), http.MethodPatch,
		"/ocpi/2.3.0/locations/BE/BEC/LOC1/3256", strings.NewReader(
			`{"status":"CHARGING","last_updated":"2019-06-24T13:00:00Z"}`,
		),
	)
	received.Header.Set("Content-Type", "application/json")

	handler.ServeHTTP(httptest.NewRecorder(), received)
	// Output:
	// 3256: {"status":"CHARGING","last_updated":"2019-06-24T13:00:00Z"}
}
