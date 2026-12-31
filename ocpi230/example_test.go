//go:build !functional && !integration

package ocpi230_test

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

// An eMSP asks a CPO for one Location.
func ExampleNewGetObject() {
	locationId, _ := types.NewCiString36("LOC1")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")

	request, err := ocpi230.NewGetObject(ocpi230.GetObjectFields{
		LocationId: locationId, EvseUid: nil, ConnectorId: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/locations/LOC1 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(http.MethodGet, "/LOC1/3256", nil)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetList:
		fmt.Println("the list", request.Page())
	case ocpi230.GetObject:
		fmt.Println("one object", request.LocationId(), request.EvseUid())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// one object LOC1 3256
}

// A CPO pushes a Connector to the endpoint URL of an eMSP.
func ExampleNewPutConnector() {
	countryCode, _ := types.NewCiString2("BE")
	partyId, _ := types.NewCiString3("BEC")
	locationId, _ := types.NewCiString36("LOC1")
	evseUid, _ := types.NewCiString36("3256")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")

	connector, err := ocpi230http.Decode[types.Connector]([]byte(`{
		"id": "1", "standard": "IEC_62196_T2", "format": "SOCKET",
		"power_type": "AC_3_PHASE", "max_voltage": 230, "max_amperage": 32,
		"last_updated": "2019-06-24T12:39:09Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPutConnector(ocpi230.PutConnectorFields{
		CountryCode: countryCode, PartyId: partyId, LocationId: locationId,
		EvseUid: evseUid, Connector: connector.Value,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// PUT https://www.server.com/ocpi/2.3.0/locations/BE/BEC/LOC1/3256/1 <nil>
}

// A CPO pushes the new status of an EVSE.
func ExampleNewPatchEVSE() {
	countryCode, _ := types.NewCiString2("BE")
	partyId, _ := types.NewCiString3("BEC")
	locationId, _ := types.NewCiString36("LOC1")
	evseUid, _ := types.NewCiString36("3256")
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/locations")

	changes, err := ocpi230http.NewPatch[types.EVSE]([]byte(
		`{"status": "CHARGING", "last_updated": "2019-06-24T13:00:00Z"}`,
	))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPatchEVSE(ocpi230.PatchEVSEFields{
		CountryCode: countryCode, PartyId: partyId, LocationId: locationId,
		EvseUid: evseUid, Patch: changes,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// PATCH https://www.server.com/ocpi/2.3.0/locations/BE/BEC/LOC1/3256 <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseReceiver() {
	request, err := ocpi230.ParseReceiver(
		http.MethodGet, "/BE/BEC/LOC1/3256", nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetClientOwnedObject:
		fmt.Println("GET", request.LocationId(), request.EvseUid())
	case ocpi230.PutEVSE:
		fmt.Println("PUT", request.LocationId(), request.EVSE().Status())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// GET LOC1 3256
}

// An eMSP gets the new status of an EVSE, and changes the EVSE that it has
// stored.
func ExamplePatchEVSE() {
	stored, err := ocpi230http.Decode[types.EVSE]([]byte(`{
		"uid": "3256", "status": "AVAILABLE", "connectors": [{
			"id": "1", "standard": "IEC_62196_T2", "format": "SOCKET",
			"power_type": "AC_3_PHASE", "max_voltage": 230,
			"max_amperage": 32, "last_updated": "2019-06-24T12:39:09Z"
		}], "last_updated": "2019-06-24T12:39:09Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.ParseReceiver(
		http.MethodPatch, "/BE/BEC/LOC1/3256", []byte(
			`{"status": "CHARGING", "last_updated": "2019-06-24T13:00:00Z"}`,
		),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	if request, ok := request.(ocpi230.PatchEVSE); ok {
		changed, err := request.Patch().Apply(stored.Value)
		fmt.Println(request.EvseUid(), changed.Value.Status(), err)
	}
	// Output:
	// 3256 CHARGING <nil>
}
