//go:build !unit && !integration

package ocpi230_test

import (
	"errors"
	"io"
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
	httpEndpointPath = "/ocpi/2.3.0/locations"
	jsonType         = "application/json"
	contentType      = "Content-Type"
	queryField       = "query"
	patchBody        = `{"status":"CHARGING",` +
		`"last_updated":"2019-06-24T13:00:00Z"}`
	// hardPath has an identifier with a "/", a "?" and a "%".
	hardPath = "/BE/BEC/A%2Fb%3Fc%25/3256"
)

// need returns value, or stops the test if there is an error.
func need[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

// party returns the party with the country code and the party ID.
func party(t *testing.T, countryCode, partyId string) *ocpi230http.Party {
	t.Helper()

	created := need[ocpi230http.Party](t)(ocpi230http.NewParty(
		ocpi230http.PartyFields{
			CountryCode: need[types.CiString2](t)(
				types.NewCiString2(countryCode),
			),
			PartyId: need[types.CiString3](t)(types.NewCiString3(partyId)),
		},
	))

	return &created
}

// newHeaders returns the headers of a request from a CPO to an eMSP.
func newHeaders(t *testing.T) ocpi230.Headers {
	t.Helper()

	return ocpi230.Headers{
		IDs: need[ocpi230http.MessageIDs](t)(ocpi230http.NewMessageIDs(
			ocpi230http.MessageIDsFields{
				RequestId: requestId, CorrelationId: correlationId,
			},
		)),
		Routing: ocpi230http.Routing{
			To: party(t, "NL", "TNM"), From: party(t, "BE", "BEC"),
		},
	}
}

// noHeaders returns the headers that were never set.
func noHeaders() ocpi230.Headers {
	var none ocpi230.Headers

	return none
}

// newFields returns the parts of an HTTP request to the endpoint URL of server.
func newFields(
	t *testing.T, server string, sent ocpi230.Request,
) ocpi230.HTTPRequestFields {
	t.Helper()

	return ocpi230.HTTPRequestFields{
		Endpoint: need[types.URL](t)(types.NewURL(server + httpEndpointPath)),
		Token: need[ocpi230http.CredentialsToken](t)(
			ocpi230http.NewCredentialsToken("example-token"),
		),
		Headers: newHeaders(t),
		Request: sent,
	}
}

// send sends the request to a server that reads it with read, and returns what
// the server read.
//
//nolint:ireturn // The request decides the type.
func send(
	t *testing.T, sent ocpi230.Request,
	read func(received *http.Request) (ocpi230.Request, error),
) ocpi230.Request {
	t.Helper()

	var got ocpi230.Request

	want := newFields(t, "https://www.server.com", sent)

	server := httptest.NewServer(http.StripPrefix(
		httpEndpointPath, http.HandlerFunc(
			func(_ http.ResponseWriter, received *http.Request) {
				var err error

				got, err = read(received)
				if err != nil {
					t.Error(err)
				}

				checkReceivedHeaders(t, received.Header, want)
			},
		),
	))
	defer server.Close()

	created := need[*http.Request](t)(ocpi230.NewHTTPRequest(
		t.Context(), newFields(t, server.URL, sent),
	))

	response, err := server.Client().Do(created)
	if err != nil {
		t.Fatal(err)
	}

	err = response.Body.Close()
	if err != nil {
		t.Error(err)
	}

	return got
}

// checkReceivedHeaders checks that header holds the headers in want.
func checkReceivedHeaders(
	t *testing.T, header http.Header, want ocpi230.HTTPRequestFields,
) {
	t.Helper()

	token, err := ocpi230http.ParseAuthorization(header)
	if err != nil || !token.Equal(want.Token) {
		t.Errorf("got the token %v, %v", token, err)
	}

	headers, err := ocpi230.ParseHeaders(header)
	if err != nil || !reflect.DeepEqual(headers, want.Headers) {
		t.Errorf("got the headers %v, %v", headers, err)
	}

	wantType := ""
	if want.Request.Body() != nil {
		wantType = jsonType
	}

	if got := header.Get(contentType); got != wantType {
		t.Errorf("got the Content-Type %q, want %q", got, wantType)
	}
}

func TestHTTPRequest_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	query := url.Values{"limit": {"10"}, "offset": {"20"}}

	for _, sent := range []ocpi230.Request{
		need[ocpi230.Request](t)(ocpi230.ParseSender(
			http.MethodGet, "", query,
		)),
		need[ocpi230.Request](t)(ocpi230.ParseSender(
			http.MethodGet, "/A%2Fb/3256/1", nil,
		)),
	} {
		got := send(t, sent, ocpi230.ReadSenderRequest)
		if !reflect.DeepEqual(got, sent) {
			t.Errorf("got %v, want %v", got, sent)
		}
	}

	for _, sent := range []ocpi230.Request{
		need[ocpi230.Request](t)(ocpi230.ParseReceiver(
			http.MethodGet, hardPath, nil,
		)),
		need[ocpi230.Request](t)(ocpi230.ParseReceiver(
			http.MethodPatch, hardPath, []byte(patchBody),
		)),
	} {
		got := send(t, sent, ocpi230.ReadReceiverRequest)
		if !reflect.DeepEqual(got, sent) {
			t.Errorf("got %v, want %v", got, sent)
		}
	}
}

// checkFields checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFields(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

func TestNewHTTPRequest_NeedsATokenAndTheIDs(t *testing.T) {
	t.Parallel()

	fields := newFields(t, "https://www.server.com", ocpi230.GetList{})
	fields.Token = ocpi230http.CredentialsToken{}
	fields.Headers = noHeaders()
	fields.Endpoint = types.URL{}

	got, err := ocpi230.NewHTTPRequest(t.Context(), fields)
	if got != nil {
		t.Errorf("got %v, want no request", got)
	}

	checkFields(
		t, err, types.ErrEmptyValue,
		"Authorization", "X-Request-ID", "X-Correlation-ID", "endpoint",
	)

	fields.Request = nil
	_, err = ocpi230.NewHTTPRequest(t.Context(), fields)
	checkFields(t, err, types.ErrEmptyValue, "request")
}

// newReceived returns a PATCH that a server received.
func newReceived(
	t *testing.T, mediaType string, body io.Reader,
) *http.Request {
	t.Helper()

	received := httptest.NewRequestWithContext(
		t.Context(), http.MethodPatch, hardPath, body,
	)
	if mediaType != "" {
		received.Header.Set(contentType, mediaType)
	}

	return received
}

func TestReadSenderRequest_RefusesAQueryThatIsNotValid(t *testing.T) {
	t.Parallel()

	for query, fields := range map[string][]string{
		"date_from=%zz":         {queryField},
		"limit=10;offset=20":    {queryField},
		"limit=5&date_from=%zz": {queryField},
		"limit=-1&offset=%zz":   {queryField, "limit"},
	} {
		received := httptest.NewRequestWithContext(
			t.Context(), http.MethodGet, "/", nil,
		)
		received.URL.RawQuery = query

		got, err := ocpi230.ReadSenderRequest(received)
		if got != nil {
			t.Errorf("%q: got %v, want no request", query, got)
		}

		checkFields(t, err, types.ErrInvalidValue, fields...)
	}
}

func TestReadSenderRequest_IgnoresTheQueryOfAnObject(t *testing.T) {
	t.Parallel()

	received := httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/LOC1", nil,
	)
	received.URL.RawQuery = "limit=%zz"

	got, err := ocpi230.ReadSenderRequest(received)
	if err != nil || got == nil {
		t.Errorf("got %v, %v", got, err)
	}

	received.Method = http.MethodPost
	received.URL.Path = "/"

	_, err = ocpi230.ReadSenderRequest(received)
	if !errors.Is(err, ocpi230http.ErrMethodNotAllowed) ||
		types.ValidationErrors(err) != nil {
		t.Errorf("got %v, want only the method", err)
	}
}

func TestReadReceiverRequest_NeedsJSONAsTheContentType(t *testing.T) {
	t.Parallel()

	for _, mediaType := range []string{
		jsonType, "Application/JSON", jsonType + "; charset=utf8",
	} {
		got, err := ocpi230.ReadReceiverRequest(
			newReceived(t, mediaType, strings.NewReader(patchBody)),
		)
		if err != nil || got == nil {
			t.Errorf("%q: got %v, %v", mediaType, got, err)
		}
	}

	for mediaType, want := range map[string]error{
		"":                    types.ErrEmptyValue,
		"text/plain":          types.ErrInvalidValue,
		"application/json; =": types.ErrInvalidValue,
	} {
		got, err := ocpi230.ReadReceiverRequest(
			newReceived(t, mediaType, strings.NewReader(patchBody)),
		)
		if got != nil {
			t.Errorf("%q: got %v, want no request", mediaType, got)
		}

		checkFields(t, err, want, contentType)
	}
}

func TestReadReceiverRequest_ReportsABodyThatIsTooLarge(t *testing.T) {
	t.Parallel()

	const limit = 10

	received := newReceived(t, jsonType, strings.NewReader(patchBody))
	received.Body = http.MaxBytesReader(
		httptest.NewRecorder(), received.Body, limit,
	)

	got, err := ocpi230.ReadReceiverRequest(received)

	tooLarge, found := errors.AsType[*http.MaxBytesError](err)
	if got != nil || !found || tooLarge.Limit != limit {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestHeaders_Reply(t *testing.T) {
	t.Parallel()

	sent := newHeaders(t)
	got := sent.Reply()

	if got.IDs != sent.IDs || got.Routing.To != sent.Routing.From ||
		got.Routing.From != sent.Routing.To {
		t.Errorf("got %v for %v", got, sent)
	}
}

func TestParseHeaders_ReportsEachHeader(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseHeaders(http.Header{
		"Ocpi-To-Party-Id": {"TNM"},
	})
	if !reflect.DeepEqual(got, noHeaders()) {
		t.Errorf("got %v, want no headers", got)
	}

	checkFields(
		t, err, types.ErrEmptyValue,
		"X-Request-ID", "X-Correlation-ID", "OCPI-to-country-code",
	)
}
