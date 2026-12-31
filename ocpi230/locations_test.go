//go:build !functional && !integration

package ocpi230_test

import (
	"errors"
	"net/http"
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
	endpointPath = "/ocpi/2.3.0/locations"
	endpoint     = "https://www.server.com" + endpointPath

	locationId = "LOC1"
	evseId     = "3256"

	limitName  = "limit"
	offsetName = "offset"

	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"
)

// must returns value, or stops the test if there is an error.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatal(err)
		}

		return value
	}
}

// newId returns the CiString(36) in text.
func newId(t *testing.T, text string) types.CiString36 {
	t.Helper()

	return must[types.CiString36](t)(types.NewCiString36(text))
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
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

// checkRequest checks the method, the URL and the body of a request.
func checkRequest(
	t *testing.T, got ocpi230.Request, method, path, body string,
) {
	t.Helper()

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil || text != endpoint+path {
		t.Errorf("got the URL %s, %v, want %s", text, err, endpoint+path)
	}

	if got.Method() != method || string(got.Body()) != body {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}

func TestGetList_KeepsThePage(t *testing.T) {
	t.Parallel()

	query := url.Values{limitName: {"100"}, offsetName: {"50"}}

	page := must[ocpi230http.PageRequest](t)(ocpi230http.ParsePageRequest(
		query,
	))
	sent := ocpi230.NewGetList(page)
	checkRequest(t, sent, http.MethodGet, "?limit=100&offset=50", "")

	if !reflect.DeepEqual(sent.Page(), page) {
		t.Errorf("got the page %v, want %v", sent.Page(), page)
	}

	for _, path := range []string{"", "/"} {
		got, err := ocpi230.ParseSender(
			http.MethodGet, path, query,
		)
		if err != nil || !reflect.DeepEqual(got, sent) {
			t.Errorf("%q: got %v, %v, want %v", path, got, err, sent)
		}
	}
}

// The request says that it starts at offset 0, so its URL must say so too.
func TestGetList_RefusesAnEndpointWithAPage(t *testing.T) {
	t.Parallel()

	sent := ocpi230.NewGetList(ocpi230http.PageRequest{})
	address := must[types.URL](t)(types.NewURL(endpoint + "?offset=100"))

	text, err := sent.URL(address)
	if text != "" || !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("got %q, %v", text, err)
	}
}

func TestGetObject_NamesEachObject(t *testing.T) {
	t.Parallel()

	evseUid, connectorId := newId(t, evseId), newId(t, "1")

	for path, fields := range map[string]ocpi230.GetObjectFields{
		"/LOC1": {
			LocationId: newId(t, locationId), EvseUid: nil, ConnectorId: nil,
		},
		"/LOC1/3256": {
			LocationId: newId(t, locationId), EvseUid: &evseUid,
			ConnectorId: nil,
		},
		"/LOC1/3256/1": {
			LocationId: newId(t, locationId), EvseUid: &evseUid,
			ConnectorId: &connectorId,
		},
	} {
		sent := must[ocpi230.GetObject](t)(ocpi230.NewGetObject(fields))
		checkRequest(t, sent, http.MethodGet, path, "")

		got := ocpi230.GetObjectFields{
			LocationId: sent.LocationId(), EvseUid: sent.EvseUid(),
			ConnectorId: sent.ConnectorId(),
		}
		if !reflect.DeepEqual(got, fields) {
			t.Errorf("got %v, want %v", got, fields)
		}

		received, err := ocpi230.ParseSender(http.MethodGet, path, nil)
		if err != nil || !reflect.DeepEqual(received, sent) {
			t.Errorf("%s: got %v, %v, want %v", path, received, err, sent)
		}
	}
}

func TestGetObject_ConnectorNeedsAnEVSE(t *testing.T) {
	t.Parallel()

	connectorId := newId(t, "1")

	_, err := ocpi230.NewGetObject(ocpi230.GetObjectFields{
		LocationId: types.CiString36{}, EvseUid: nil, ConnectorId: &connectorId,
	})

	checkFaults(t, err, types.ErrEmptyValue, locationIdName, evseUidName)
}

func TestParseSender_Refuses(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseSender(http.MethodGet, "/LOC1/3256/1/2", nil)
	checkRefused(t, got, err, ocpi230http.ErrUnknownRequest)

	got, err = ocpi230.ParseSender(http.MethodPut, "/LOC1", nil)
	checkRefused(t, got, err, ocpi230http.ErrMethodNotAllowed)

	got, err = ocpi230.ParseSender(http.MethodGet, "//3256/", nil)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(t, err, types.ErrEmptyValue, locationIdName, connectorIdName)

	got, err = ocpi230.ParseSender(
		http.MethodGet, "", url.Values{limitName: {"-1"}},
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, limitName)
}

// checkRefused checks that there is no request, and that err wraps one of
// kinds.
func checkRefused(
	t *testing.T, got ocpi230.Request, err error, kinds ...error,
) {
	t.Helper()

	if got != nil || !slices.ContainsFunc(kinds, func(kind error) bool {
		return errors.Is(err, kind)
	}) {
		t.Errorf("got %v, %v, want no request and one of %v", got, err, kinds)
	}
}

// FuzzParseSender checks that a request that ParseSender accepts is the same
// after it is sent again.
func FuzzParseSender(f *testing.F) {
	for _, seed := range []string{"", "/LOC1/3256/1", "/A%2FB", "/..", "//"} {
		f.Add(seed, "10", "2019-01-28T12:00:00Z")
	}

	f.Fuzz(func(t *testing.T, path, limit, dateFrom string) {
		got, err := ocpi230.ParseSender(http.MethodGet, path, url.Values{
			limitName: {limit}, "date_from": {dateFrom},
		})
		if err != nil {
			checkRefused(
				t, got, err, ocpi230http.ErrUnknownRequest,
				types.ErrEmptyValue, types.ErrInvalidValue,
			)

			return
		}

		checkSentAgain(t, got, func(
			path string, query url.Values,
		) (ocpi230.Request, error) {
			return ocpi230.ParseSender(http.MethodGet, path, query)
		})
	})
}

// checkSentAgain checks that parse reads the same request from its URL.
func checkSentAgain(
	t *testing.T, want ocpi230.Request,
	parse func(path string, query url.Values) (ocpi230.Request, error),
) {
	t.Helper()

	address, err := want.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil {
		checkDotSegments(t, err)

		return
	}

	sent := must[*url.URL](t)(url.Parse(address))

	got, err := parse(
		strings.TrimPrefix(sent.EscapedPath(), endpointPath), sent.Query(),
	)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

// checkDotSegments checks that each fault in err is an identifier "." or "..",
// the only ones that a URL cannot hold.
func checkDotSegments(t *testing.T, err error) {
	t.Helper()

	faults := types.ValidationErrors(err)
	if faults == nil || slices.ContainsFunc(
		faults, func(fault *types.ValidationError) bool {
			return fault.Value != "." && fault.Value != ".."
		},
	) {
		t.Errorf("got %v, want only faults of dot segments", err)
	}
}
