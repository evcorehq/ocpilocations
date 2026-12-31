//go:build !functional && !integration

package ocpi230_test

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

const (
	lastUpdatedName = "last_updated"

	// dateEnd is the end of a patch: its last_updated.
	dateEnd           = `"last_updated":"2026-12-30T08:00:00Z"}`
	statusJSON        = `{"status":"CHARGING",` + dateEnd
	locationPatchJSON = `{"id":"loc1","name":"Gent",` + dateEnd
	connectorPatch    = `{"id":"1","max_amperage":16,` + dateEnd
)

// changesOf returns the patch in body.
func changesOf[T ocpi230http.Patchable](
	t *testing.T, body string,
) ocpi230http.Patch[T] {
	t.Helper()

	return must[ocpi230http.Patch[T]](t)(
		ocpi230http.NewPatch[T]([]byte(body)),
	)
}

// newOwner returns the country code and the party ID of the CPO.
func newOwner(t *testing.T) (types.CiString2, types.CiString3) {
	t.Helper()

	return must[types.CiString2](t)(types.NewCiString2("BE")),
		must[types.CiString3](t)(types.NewCiString3("BEC"))
}

func TestPatch_SendsAndReadsEachObject(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)

	location := must[ocpi230.PatchLocation](t)(ocpi230.NewPatchLocation(
		ocpi230.PatchLocationFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId),
			Patch:      changesOf[types.Location](t, locationPatchJSON),
		},
	))
	evse := must[ocpi230.PatchEVSE](t)(ocpi230.NewPatchEVSE(
		ocpi230.PatchEVSEFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			Patch: changesOf[types.EVSE](t, statusJSON),
		},
	))
	connector := must[ocpi230.PatchConnector](t)(ocpi230.NewPatchConnector(
		ocpi230.PatchConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			ConnectorId: newId(t, "1"),
			Patch:       changesOf[types.Connector](t, connectorPatch),
		},
	))

	for _, test := range []struct {
		sent       ocpi230.Request
		path, body string
	}{
		{location, locationPath, locationPatchJSON},
		{evse, evsePath, statusJSON},
		{connector, connectorPath, connectorPatch},
	} {
		checkRequest(t, test.sent, http.MethodPatch, test.path, test.body)

		got, err := ocpi230.ParseReceiver(
			http.MethodPatch, test.path, []byte(test.body),
		)
		if err != nil || !reflect.DeepEqual(got, test.sent) {
			t.Errorf("got %v, %v, want %v", got, err, test.sent)
		}
	}

	if evse.EvseUid() != connector.EvseUid() ||
		connector.ConnectorId() != newId(t, "1") {
		t.Errorf("got %s, %s", connector.EvseUid(), connector.ConnectorId())
	}
}

func TestPatch_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var noLocation ocpi230.PatchLocationFields

	_, err := ocpi230.NewPatchLocation(noLocation)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, lastUpdatedName,
	)

	var noEVSE ocpi230.PatchEVSEFields

	_, err = ocpi230.NewPatchEVSE(noEVSE)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, lastUpdatedName,
	)

	var noConnector ocpi230.PatchConnectorFields

	_, err = ocpi230.NewPatchConnector(noConnector)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		locationIdName, evseUidName, connectorIdName, lastUpdatedName,
	)
}

func TestPatch_MustMatchItsParameters(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)
	fields := ocpi230.PatchLocationFields{
		CountryCode: countryCode, PartyId: partyId,
		LocationId: newId(t, locationId),
		Patch: changesOf[types.Location](
			t, `{"country_code":"NL","party_id":1,"id":"LOC2",`+dateEnd,
		),
	}

	got, err := ocpi230.NewPatchLocation(fields)
	checkFaults(
		t, err, types.ErrInvalidValue, countryCodeName, partyIdName, idName,
	)

	if got.Body() != nil {
		t.Errorf("got %v", got)
	}

	fields.Patch = changesOf[types.Location](t, `{"id":null,`+dateEnd)

	_, err = ocpi230.NewPatchLocation(fields)
	if err != nil {
		t.Errorf("an id that is null: %v", err)
	}
}

func TestPatch_CannotRenameAnEVSEOrAConnector(t *testing.T) {
	t.Parallel()

	countryCode, partyId := newOwner(t)

	evse, err := ocpi230.NewPatchEVSE(ocpi230.PatchEVSEFields{
		CountryCode: countryCode, PartyId: partyId,
		LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
		Patch: changesOf[types.EVSE](t, `{"uid":"2",`+dateEnd),
	})
	checkFaults(t, err, types.ErrInvalidValue, "uid")

	connector, err := ocpi230.NewPatchConnector(
		ocpi230.PatchConnectorFields{
			CountryCode: countryCode, PartyId: partyId,
			LocationId: newId(t, locationId), EvseUid: newId(t, evseId),
			ConnectorId: newId(t, "2"),
			Patch:       changesOf[types.Connector](t, connectorPatch),
		},
	)
	checkFaults(t, err, types.ErrInvalidValue, idName)

	if evse.Body() != nil || connector.Body() != nil {
		t.Errorf("got %v, %v", evse, connector)
	}
}

func TestParseReceiver_PatchMustMatchTheURL(t *testing.T) {
	t.Parallel()

	const other = `{"country_code":"NL","party_id":"TNM","id":"2","uid":"2",` +
		dateEnd

	for path, fields := range map[string][]string{
		locationPath:  {countryCodeName, partyIdName, idName},
		evsePath:      {"uid"},
		connectorPath: {idName},
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPatch, path, []byte(other),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, fields...)
	}

	got, err := ocpi230.ParseReceiver(
		http.MethodPatch, connectorPath, []byte(`{"id":1,`+dateEnd),
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, idName)

	_, err = ocpi230.ParseReceiver(
		http.MethodPatch, connectorPath, []byte(`{"id":null,`+dateEnd),
	)
	if err != nil {
		t.Errorf("an id that is null: %v", err)
	}
}

func TestParseReceiver_ComparesTheOtherIdentifiersOfAPatch(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseReceiver(
		http.MethodPatch, "/BE//LOC2", []byte(locationPatchJSON),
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

func TestParseReceiver_ComparesAPatchWithAWrongDate(t *testing.T) {
	t.Parallel()

	for body, want := range map[string][]string{
		`{"id":"LOC2"}`:                     {lastUpdatedName, idName},
		`{"id":"LOC2","last_updated":1}`:    {lastUpdatedName, idName},
		`{"id":null,"last_updated":1}`:      {lastUpdatedName},
		`{"id":"LOC1","last_updated":null}`: {lastUpdatedName},
		`["id"]`:                            {""},
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPatch, locationPath, []byte(body),
		)
		if got != nil {
			t.Errorf("%s: got %v", body, got)
		}

		if !slices.EqualFunc(
			types.ValidationErrors(err), want,
			func(fault *types.ValidationError, field string) bool {
				return fault.Field == field
			},
		) {
			t.Errorf("%s: got %v, want faults of %q", body, err, want)
		}
	}
}

func TestParseReceiver_PatchNeedsLastUpdated(t *testing.T) {
	t.Parallel()

	for _, path := range []string{locationPath, evsePath, connectorPath} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPatch, path, []byte("{}"),
		)
		checkRefused(t, got, err, types.ErrEmptyValue)
		checkFaults(t, err, types.ErrEmptyValue, lastUpdatedName)
	}

	got, err := ocpi230.ParseReceiver(http.MethodPatch, "/BE//LOC1", nil)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)
	checkFaults(t, err, types.ErrEmptyValue, partyIdName)
}
