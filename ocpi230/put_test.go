//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

const (
	once = 1

	idName = "id"

	connectorJSON = `{"id":"1","standard":"IEC_62196_T2","format":"SOCKET",` +
		`"power_type":"AC_3_PHASE","max_voltage":230,"max_amperage":32,` +
		`"last_updated":"2019-06-24T12:39:09Z"}`
	evseJSON = `{"uid":"3256","status":"AVAILABLE","connectors":[` +
		connectorJSON + `],"last_updated":"2019-06-24T12:39:09Z"}`
	locationJSON = `{"country_code":"BE","party_id":"BEC","id":"LOC1",` +
		`"publish":true,"address":"F.Rooseveltlaan 3A","city":"Gent",` +
		`"country":"BEL","coordinates":{"latitude":"51.047599",` +
		`"longitude":"3.729944"},"time_zone":"Europe/Brussels",` +
		`"last_updated":"2019-06-24T12:39:09Z"}`
)

// object returns the object in text.
//
//nolint:ireturn // T is a concrete class of ocpi230types.
func object[T ocpi230http.Object](t *testing.T, text string) T {
	t.Helper()

	return must[ocpi230http.Decoded[T]](t)(
		ocpi230http.Decode[T]([]byte(text)),
	).Value
}

func TestPut_SendsEachObject(t *testing.T) {
	t.Parallel()

	countryCode := must[types.CiString2](t)(types.NewCiString2("BE"))
	partyId := must[types.CiString3](t)(types.NewCiString3("BEC"))

	location := must[ocpi230.PutLocation](t)(ocpi230.NewPutLocation(
		object[types.Location](t, locationJSON),
	))
	checkRequest(t, location, http.MethodPut, locationPath, locationJSON)

	evse := must[ocpi230.PutEVSE](t)(ocpi230.NewPutEVSE(
		ocpi230.PutEVSEFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId),
			EVSE:       object[types.EVSE](t, evseJSON),
		},
	))
	checkRequest(t, evse, http.MethodPut, evsePath, evseJSON)

	connector := must[ocpi230.PutConnector](t)(ocpi230.NewPutConnector(
		ocpi230.PutConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			Connector: object[types.Connector](t, connectorJSON),
		},
	))
	checkRequest(t, connector, http.MethodPut, connectorPath, connectorJSON)
}

func TestPut_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	_, err := ocpi230.NewPutLocation(types.Location{})
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, locationIdName,
	)

	var noEVSE ocpi230.PutEVSEFields

	_, err = ocpi230.NewPutEVSE(noEVSE)
	checkFaults(
		t, err, types.ErrEmptyValue,
		countryCodeName, partyIdName, locationIdName, evseUidName,
	)

	var noConnector ocpi230.PutConnectorFields

	_, err = ocpi230.NewPutConnector(noConnector)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, connectorIdName,
	)
}

func TestPut_ZeroValueHasNoIdentifiers(t *testing.T) {
	t.Parallel()

	var (
		evse      ocpi230.PutEVSE
		connector ocpi230.PutConnector
	)

	for _, id := range []types.CiString36{
		evse.EvseUid(), connector.EvseUid(), connector.ConnectorId(),
	} {
		if id != (types.CiString36{}) {
			t.Errorf("got %s", id)
		}
	}
}

// receive returns the PUT request that ParseReceiver reads, which must be a T.
//
//nolint:ireturn // T is a concrete type of ocpi230.
func receive[T ocpi230.Request](t *testing.T, path, body string) T {
	t.Helper()

	got, err := ocpi230.ParseReceiver(http.MethodPut, path, []byte(body))
	if err != nil {
		t.Fatal(err)
	}

	checkRequest(t, got, http.MethodPut, path, body)

	put, ok := got.(T)
	if !ok {
		t.Fatalf("got a %T", got)
	}

	return put
}

func TestParseReceiver_ReadsEachPut(t *testing.T) {
	t.Parallel()

	location := receive[ocpi230.PutLocation](t, locationPath, locationJSON)
	evse := receive[ocpi230.PutEVSE](t, evsePath, evseJSON)
	connector := receive[ocpi230.PutConnector](
		t, connectorPath, connectorJSON,
	)

	got := []string{
		location.CountryCode().Value(), location.PartyId().Value(),
		location.LocationId().Value(), location.Location().Id().Value(),
		evse.EvseUid().Value(), evse.EVSE().Uid().Value(),
		connector.EvseUid().Value(), connector.ConnectorId().Value(),
		connector.Connector().Id().Value(),
	}
	want := []string{
		"BE", "BEC", locationId, locationId, evseId, evseId, evseId, "1", "1",
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParseReceiver_ReturnsUnknownFields(t *testing.T) {
	t.Parallel()

	body := `{"vendor":1,` + strings.TrimPrefix(evseJSON, "{")
	checkUnknownCopied(
		t, receive[ocpi230.PutEVSE](t, evsePath, body).Unknown,
	)
}

func TestParseReceiver_BodyMustMatchTheURL(t *testing.T) {
	t.Parallel()

	for path, test := range map[string]struct {
		body   string
		fields []string
	}{
		"/be/bec/loc1": {locationJSON, nil},
		"/NL/TNM/LOC2": {
			locationJSON, []string{countryCodeName, partyIdName, idName},
		},
		"/BE/BEC/LOC1/1":   {evseJSON, []string{"uid"}},
		"/BE/BEC/LOC1/1/2": {connectorJSON, []string{idName}},
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPut, path, []byte(test.body),
		)
		if (got == nil) != (err != nil) {
			t.Errorf("%s: got %v, %v", path, got, err)
		}

		checkFaults(t, err, types.ErrInvalidValue, test.fields...)
	}
}

func TestParseReceiver_ReportsTheURLAndTheBody(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseReceiver(
		http.MethodPut, "/BE//LOC1",
		[]byte(strings.Replace(locationJSON, `"id":"LOC1",`, "", once)),
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
	checkFaults(t, err, types.ErrEmptyValue, partyIdName, idName)

	got, err = ocpi230.ParseReceiver(http.MethodPut, evsePath, nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)
}

func TestParseReceiver_ComparesTheOtherIdentifiers(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseReceiver(
		http.MethodPut, "/BE//LOC2", []byte(locationJSON),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{partyIdName, idName},
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want the faults of the URL and the body", err)
	}
}

// FuzzParseReceiver checks that a request that ParseReceiver accepts gives the
// same request after it is sent again.
func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodPut, locationPath, []byte(locationJSON))
	f.Add(http.MethodPut, evsePath, []byte(evseJSON))
	f.Add(http.MethodPut, connectorPath, []byte(connectorJSON))
	f.Add(http.MethodPatch, locationPath, []byte(locationPatchJSON))
	f.Add(http.MethodPatch, evsePath, []byte(statusJSON))
	f.Add(http.MethodPatch, connectorPath, []byte(statusJSON))
	f.Add(http.MethodGet, "/BE/BEC/A%2FB", []byte(nil))
	f.Add(http.MethodGet, "/BE/BEC/..", []byte(nil))

	f.Fuzz(func(t *testing.T, method, path string, body []byte) {
		got, err := ocpi230.ParseReceiver(method, path, body)
		if err != nil {
			checkRefused(
				t, got, err, ocpi230http.ErrUnknownRequest,
				ocpi230http.ErrMethodNotAllowed, types.ErrEmptyValue,
				types.ErrInvalidValue, ocpi230http.ErrInvalidJSON,
			)

			return
		}

		text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
		if err != nil {
			checkDotSegments(t, err)

			return
		}

		again, err := ocpi230.ParseReceiver(
			method, strings.TrimPrefix(text, endpoint), got.Body(),
		)
		if err != nil || !reflect.DeepEqual(again, got) {
			t.Errorf("got %v, %v, want %v", again, err, got)
		}
	})
}

// BenchmarkParseReceiver reads the PUT of an EVSE.
func BenchmarkParseReceiver(b *testing.B) {
	body := json.RawMessage(evseJSON)

	for b.Loop() {
		_, err := ocpi230.ParseReceiver(http.MethodPut, evsePath, body)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// checkUnknownCopied fails the test unless a request returns the one unknown
// field vendor, and keeps it when a caller changes the result.
func checkUnknownCopied(
	t *testing.T, unknown func() []ocpi230http.UnknownField,
) {
	t.Helper()

	const twice = 2

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: json.RawMessage(`1`)},
	}

	for range twice {
		got := unknown()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		for _, field := range got {
			clear(field.Value)
		}
	}
}
