//go:build !unit && !integration

package ocpi230_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

const (
	wantNoResponse   = "got %v, want no response"
	examplePath      = "testdata/spec/examples/location_example.json"
	totalCount       = 2
	pageLimit        = 50
	firstItem        = 0
	noItems          = 0
	totalCountHeader = "X-Total-Count"
	limitHeader      = "X-Limit"
	belowZero        = -1
	requestIdName    = "X-Request-ID"
	tooHigh          = 600
	resultFormat     = "got %v, %v, want %v"
	secondURL        = "https://www.server.com/ocpi/2.3.0/locations?offset=50"
	emptyResponse    = `{"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}`
)

// readLocation returns the example Location of the spec.
func readLocation(t *testing.T) types.Location {
	t.Helper()

	text := need[[]byte](t)(os.ReadFile(examplePath))

	return need[ocpi230http.Decoded[types.Location]](t)(
		ocpi230http.Decode[types.Location](text),
	).Value
}

// newTime returns the time of a response.
func newTime(t *testing.T) types.DateTime {
	t.Helper()

	return need[types.DateTime](t)(types.NewDateTime("2019-06-24T13:00:00Z"))
}

// newList returns the response with a page of locations.
func newList(t *testing.T, locations ...types.Location) ocpi230.Response {
	t.Helper()

	total, limit := totalCount, pageLimit

	return need[ocpi230.Response](t)(ocpi230.NewListResponse(
		ocpi230.ListResponseFields{
			Headers: newHeaders(t).Reply(),
			Page: ocpi230http.PageResponse{
				Next:       need[*url.URL](t)(url.Parse(secondURL)),
				TotalCount: &total, Limit: &limit,
			},
			Locations: locations, Timestamp: newTime(t),
		},
	))
}

// write returns the HTTP response that a client gets.
func write(t *testing.T, sent ocpi230.Response) *http.Response {
	t.Helper()

	recorder := httptest.NewRecorder()

	err := sent.Write(recorder)
	if err != nil {
		t.Fatal(err)
	}

	return recorder.Result()
}

// arrive returns the response after it is written and read again.
func arrive(t *testing.T, sent ocpi230.Response) ocpi230.Response {
	t.Helper()

	received := write(t, sent)
	defer func() { _ = received.Body.Close() }()

	got := need[ocpi230.Response](t)(
		ocpi230.ReadResponse(received, newHeaders(t)),
	)
	if !reflect.DeepEqual(got, sent) {
		t.Errorf("got %v, want %v", got, sent)
	}

	return got
}

func TestListResponse_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	location := readLocation(t)

	got, err := arrive(t, newList(t, location)).Locations()
	if err != nil || len(got) == noItems ||
		!reflect.DeepEqual(got[firstItem].Value, location) {
		t.Errorf(resultFormat, got, err, location)
	}

	empty := newList(t)
	if string(empty.Body.Data) != "[]" {
		t.Errorf("got the data %s for an empty page", empty.Body.Data)
	}

	got, err = arrive(t, empty).Locations()
	if err != nil || len(got) != noItems {
		t.Errorf("got %v, %v, want an empty list", got, err)
	}
}

func TestNewListResponse_NeedsTheCounts(t *testing.T) {
	t.Parallel()

	var none types.Location

	got, err := ocpi230.NewListResponse(ocpi230.ListResponseFields{
		Headers: newHeaders(t).Reply(),
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Locations: nil, Timestamp: newTime(t),
	})
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(t, err, types.ErrEmptyValue, totalCountHeader, limitHeader)

	_, err = ocpi230.NewObjectResponse(
		ocpi230.ObjectResponseFields[types.Location]{
			Headers: newHeaders(t), Object: none, Timestamp: newTime(t),
		},
	)
	if !errors.Is(err, types.ErrEmptyValue) {
		t.Errorf("got %v for a Location that was never set", err)
	}
}

// noResponse returns the zero value, which every error comes with.
func noResponse() ocpi230.Response {
	var none ocpi230.Response

	return none
}

// checkObject checks that the object is the same after its response is read.
func checkObject[T types.Location | types.EVSE | types.Connector](
	t *testing.T, object T,
) {
	t.Helper()

	sent := need[ocpi230.Response](t)(ocpi230.NewObjectResponse(
		ocpi230.ObjectResponseFields[T]{
			Headers: newHeaders(t).Reply(), Object: object,
			Timestamp: newTime(t),
		},
	))

	got, err := ocpi230.ObjectIn[T](arrive(t, sent))
	if err != nil || !reflect.DeepEqual(got.Value, object) {
		t.Errorf(resultFormat, got.Value, err, object)
	}
}

func TestObjectResponse_ArrivesAsItWasSent(t *testing.T) {
	t.Parallel()

	location := readLocation(t)
	evse := location.Evses()[firstItem]

	checkObject(t, location)
	checkObject(t, evse)
	checkObject(t, evse.Connectors()[firstItem])
}

// newAnswer returns a response without data.
func newAnswer(
	t *testing.T, status int, code ocpi230http.StatusCode,
) ocpi230.Response {
	t.Helper()

	return ocpi230.Response{
		HTTPStatus: status, Headers: newHeaders(t).Reply(),
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Body: ocpi230http.Response{
			Data: nil, StatusCode: code, StatusMessage: nil,
			Timestamp: newTime(t), Unknown: nil,
		},
	}
}

func TestResponse_HasNoObjectsWithoutSuccess(t *testing.T) {
	t.Parallel()

	for _, sent := range []ocpi230.Response{
		newAnswer(t, http.StatusOK, ocpi230http.StatusCodeInvalidParameters),
		newAnswer(t, http.StatusNotFound, ocpi230http.StatusCodeSuccess),
	} {
		got := arrive(t, sent)

		locations, err := got.Locations()
		if locations != nil || !errors.Is(err, ocpi230.ErrNoSuccess) {
			t.Errorf("got %v, %v", locations, err)
		}

		_, err = ocpi230.ObjectIn[types.EVSE](got)
		if !errors.Is(err, ocpi230.ErrNoSuccess) {
			t.Errorf("got %v, want %v", err, ocpi230.ErrNoSuccess)
		}
	}
}

func TestResponse_WithoutData(t *testing.T) {
	t.Parallel()

	got := arrive(t, newAnswer(
		t, http.StatusCreated, ocpi230http.StatusCodeSuccess,
	))

	locations, err := got.Locations()
	if err != nil || len(locations) != noItems {
		t.Errorf("got %v, %v, want an empty list", locations, err)
	}

	_, err = ocpi230.ObjectIn[types.Location](got)
	checkFields(t, err, types.ErrEmptyValue, "data")
}

func TestResponse_RefusesANegativeCount(t *testing.T) {
	t.Parallel()

	negative := belowZero
	page := ocpi230http.PageResponse{
		Next: nil, TotalCount: &negative, Limit: &negative,
	}

	got, err := ocpi230.NewListResponse(ocpi230.ListResponseFields{
		Headers: newHeaders(t).Reply(), Page: page, Locations: nil,
		Timestamp: newTime(t),
	})
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(t, err, types.ErrInvalidValue, totalCountHeader, limitHeader)

	sent := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess)
	sent.Page = page
	recorder := httptest.NewRecorder()

	checkFields(
		t, sent.Write(recorder), types.ErrInvalidValue, totalCountHeader,
		limitHeader,
	)

	if len(recorder.Header()) != noItems || recorder.Body.Len() != noItems {
		t.Errorf("got %v, %s", recorder.Header(), recorder.Body)
	}
}

func TestResponse_WriteRefusesAndWritesNothing(t *testing.T) {
	t.Parallel()

	for _, status := range []int{
		noItems, http.StatusContinue, tooHigh, http.StatusNoContent,
		http.StatusResetContent, http.StatusNotModified,
	} {
		recorder := httptest.NewRecorder()

		err := newAnswer(t, status, ocpi230http.StatusCodeSuccess).
			Write(recorder)
		checkFields(t, err, types.ErrInvalidValue, "HTTP status code")

		if len(recorder.Header()) != noItems || recorder.Body.Len() != noItems {
			t.Errorf("got %v, %s", recorder.Header(), recorder.Body)
		}
	}

	sent := newAnswer(t, http.StatusOK, ocpi230http.StatusCodeSuccess)
	sent.Headers = noHeaders()

	checkFields(
		t, sent.Write(httptest.NewRecorder()), types.ErrEmptyValue,
		requestIdName, "X-Correlation-ID",
	)
}

// newReply returns an HTTP response with body and the headers of a reply.
func newReply(t *testing.T, body io.Reader) *http.Response {
	t.Helper()

	received := write(t, newAnswer(
		t, http.StatusOK, ocpi230http.StatusCodeSuccess,
	))
	received.Body = io.NopCloser(body)

	return received
}

func TestReadResponse_ChecksTheHeaders(t *testing.T) {
	t.Parallel()

	received := newReply(t, strings.NewReader(emptyResponse))
	defer func() { _ = received.Body.Close() }()

	received.Header.Set(requestIdName, "request-2")
	received.Header.Set(limitHeader, "many")
	received.Header.Set(contentType, "text/html")

	got, err := ocpi230.ReadResponse(received, newHeaders(t))
	if !reflect.DeepEqual(got, noResponse()) {
		t.Errorf(wantNoResponse, got)
	}

	checkFields(
		t, err, types.ErrInvalidValue, requestIdName, limitHeader, contentType,
	)
}

// errReader is the fault of a connection that ends too early.
var errReader = errors.New("the connection is closed")

// brokenReader is a body that cannot be read.
type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return noItems, errReader }

func TestReadResponse_ReportsABodyWithAFault(t *testing.T) {
	t.Parallel()

	for body, want := range map[io.Reader]error{
		strings.NewReader("<html>"): ocpi230http.ErrInvalidJSON,
		strings.NewReader("{}"):     types.ErrEmptyValue,
		brokenReader{}:              errReader,
	} {
		received := newReply(t, body)

		got, err := ocpi230.ReadResponse(received, newHeaders(t))
		if !errors.Is(err, want) || !reflect.DeepEqual(got, noResponse()) {
			t.Errorf(resultFormat, got, err, want)
		}

		_ = received.Body.Close()
	}
}

// FuzzReadResponse checks that a body that ReadResponse accepts is the same
// after it is written again.
func FuzzReadResponse(f *testing.F) {
	for _, seed := range []string{
		emptyResponse, "{}", "[]", "<html>",
		`{"data":[{}],"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}`,
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, body string) {
		received := newReply(t, strings.NewReader(body))
		defer func() { _ = received.Body.Close() }()

		got, err := ocpi230.ReadResponse(received, newHeaders(t))
		if err == nil {
			// Write leaves out the fields that the spec does not name.
			got.Body.Unknown = nil
			arrive(t, got)

			return
		}

		if !reflect.DeepEqual(got, noResponse()) {
			t.Errorf("got %v with %v", got, err)
		}
	})
}
