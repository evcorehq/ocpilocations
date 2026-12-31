//go:build !unit && !integration

package ocpi230_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

const (
	fuzzServer    = "https://www.server.com"
	requestId     = "request-1"
	correlationId = "correlation-1"
)

// checkSame checks that again, the result of a second reading, is the same as
// got.
func checkSame(t *testing.T, again any, err error, got any) {
	t.Helper()

	if err != nil || !reflect.DeepEqual(again, got) {
		t.Errorf("got %v, %v, want %v", again, err, got)
	}
}

// checkNoRequest checks that a refused request is nil, and that err wraps one
// of kinds.
func checkNoRequest(
	t *testing.T, got ocpi230.Request, err error, kinds ...error,
) {
	t.Helper()

	if got != nil || !slices.ContainsFunc(kinds, func(kind error) bool {
		return errors.Is(err, kind)
	}) {
		t.Errorf("got %v, %v, want no request and one of %v", got, err, kinds)
	}
}

// resend returns the HTTP request for sent, as a server behind
// [http.StripPrefix] gets it.
func resend(t *testing.T, sent ocpi230.Request) *http.Request {
	t.Helper()

	created := need[*http.Request](t)(ocpi230.NewHTTPRequest(
		t.Context(), newFields(t, fuzzServer, sent),
	))

	target := strings.TrimPrefix(
		created.URL.String(), fuzzServer+httpEndpointPath,
	)
	created.URL = need[*url.URL](t)(url.Parse(target))

	return created
}

// FuzzReadSenderRequest checks that a list request with a query that
// ReadSenderRequest accepts is the same after it is sent again.
func FuzzReadSenderRequest(f *testing.F) {
	for _, seed := range []string{
		"", "limit=10&offset=20", "date_from=2019-01-28T12:00:00Z",
		"date_from=%zz", "limit=10;offset=20", "limit=5&limit=6", "limit=",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, query string) {
		received := httptest.NewRequestWithContext(
			t.Context(), http.MethodGet, "/", nil,
		)
		received.URL.RawQuery = query

		got, err := ocpi230.ReadSenderRequest(received)
		if err != nil {
			checkNoRequest(
				t, got, err, types.ErrEmptyValue, types.ErrInvalidValue,
			)

			return
		}

		again, err := ocpi230.ReadSenderRequest(resend(t, got))
		checkSame(t, again, err, got)
	})
}

// FuzzReadReceiverRequest checks that a PATCH that ReadReceiverRequest accepts
// is the same after it is sent again.
func FuzzReadReceiverRequest(f *testing.F) {
	f.Add(jsonType, []byte(patchBody))
	f.Add("Application/JSON; charset=utf8", []byte(patchBody))
	f.Add("text/plain", []byte(patchBody))
	f.Add("", []byte("{}"))
	f.Add(jsonType, []byte("{"))

	f.Fuzz(func(t *testing.T, mediaType string, body []byte) {
		got, err := ocpi230.ReadReceiverRequest(
			newReceived(t, mediaType, bytes.NewReader(body)),
		)
		if err != nil {
			checkNoRequest(
				t, got, err, types.ErrEmptyValue, types.ErrInvalidValue,
				ocpi230http.ErrInvalidJSON,
			)

			return
		}

		again, err := ocpi230.ReadReceiverRequest(resend(t, got))
		checkSame(t, again, err, got)
	})
}

// headerOf returns a header with each value that is not empty.
func headerOf(values map[string]string) http.Header {
	header := http.Header{}

	for name, value := range values {
		if value != "" {
			header.Set(name, value)
		}
	}

	return header
}

// FuzzParseHeaders checks that headers that ParseHeaders accepts are the same
// after they are sent again.
func FuzzParseHeaders(f *testing.F) {
	f.Add(requestId, correlationId, "NL", "TNM")
	f.Add(requestId, correlationId, "", "")
	f.Add(requestId, correlationId, "NL", "")
	f.Add("", "", "NLD", "é")

	f.Fuzz(func(
		t *testing.T, request, correlation, countryCode, partyId string,
	) {
		got, err := ocpi230.ParseHeaders(headerOf(map[string]string{
			"X-Request-ID": request, "X-Correlation-ID": correlation,
			"OCPI-to-country-code": countryCode, "OCPI-to-party-id": partyId,
		}))
		if err != nil {
			checkNoHeaders(t, got, err)

			return
		}

		fields := newFields(t, fuzzServer, ocpi230.GetList{})
		fields.Headers = got

		again, err := ocpi230.ParseHeaders(need[*http.Request](t)(
			ocpi230.NewHTTPRequest(t.Context(), fields),
		).Header)
		checkSame(t, again, err, got)
	})
}

// checkNoHeaders checks that refused headers were never set, and that err holds
// a fault.
func checkNoHeaders(t *testing.T, got ocpi230.Headers, err error) {
	t.Helper()

	if !reflect.DeepEqual(got, noHeaders()) ||
		types.ValidationErrors(err) == nil {
		t.Errorf("got %v, %v, want no headers", got, err)
	}
}
