# ocpi230

```go
import "github.com/evcorehq/ocpilocations/ocpi230"
```

Package ocpi230 has the requests of the Locations module of OCPI 2.3.0 Edition
2: their method, URL, parameters and body. With the package message of
ocpi230http it reads and writes complete HTTP messages.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Responses)
- [PATCH](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-PATCH)
- [Parents](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Parents)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Errors)

## Example

A CPO answers with a page of its Locations, and the eMSP reads it. An eMSP that
gets a second page follows the link in Page.Next.

```go
const maxObjects = 50

timestamp, _ := types.NewDateTime("2019-06-24T13:00:00Z")
ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
    RequestId: "list-1", CorrelationId: "list-1",
})
sent := message.Headers{
    IDs: ids, Routing: ocpi230http.Routing{To: nil, From: nil},
}
locations := []types.Location{}
total, limit := len(locations), maxObjects

fields := message.ListResponseFields[types.Location]{
    Headers: sent.Reply(), Objects: locations, Timestamp: timestamp,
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

found, err := message.ListIn[types.Location](read)
fmt.Println(len(found), *read.Page.TotalCount, err)
```

Output:

```text
200 {"data":[],"status_code":1000,"timestamp":"2019-06-24T13:00:00Z"}
0 0 <nil>
```

## GetClientOwnedObjectFields

| Field | Type | What it holds |
| --- | --- | --- |
| `GetObjectFields` | `GetObjectFields` | GetObjectFields holds the parameters that name the object. |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the CPO requesting data from the eMSP system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the CPO requesting data from the eMSP system." |

## GetObjectFields

| Field | Type | What it holds |
| --- | --- | --- |
| `LocationId` | `types.CiString36` | LocationId is location_id, required: "Location.id of the Location object to retrieve." |
| `EvseUid` | `*types.CiString36` | EvseUid is evse_uid: "Evse.uid, required when requesting an EVSE or Connector object." |
| `ConnectorId` | `*types.CiString36` | ConnectorId is connector_id: "Connector.id, required when requesting a Connector object." |

## PatchConnectorFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: the country code of the CPO. |
| `PartyId` | `types.CiString3` | PartyId is party_id: the party ID of the CPO. |
| `LocationId` | `types.CiString36` | LocationId is location_id: the id of the Location of the Connector. |
| `EvseUid` | `types.CiString36` | EvseUid is evse_uid: the uid of the EVSE of the Connector. |
| `ConnectorId` | `types.CiString36` | ConnectorId is connector_id: the id of the Connector to change. |
| `Patch` | `ocpi230http.Patch[types.Connector]` | Patch holds the fields of the Connector that change. |

## PatchEVSEFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: the country code of the CPO. |
| `PartyId` | `types.CiString3` | PartyId is party_id: the party ID of the CPO. |
| `LocationId` | `types.CiString36` | LocationId is location_id: the id of the Location of the EVSE. |
| `EvseUid` | `types.CiString36` | EvseUid is evse_uid: the uid of the EVSE to change. |
| `Patch` | `ocpi230http.Patch[types.EVSE]` | Patch holds the fields of the EVSE that change. |

## PatchLocationFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: the country code of the CPO. |
| `PartyId` | `types.CiString3` | PartyId is party_id: the party ID of the CPO. |
| `LocationId` | `types.CiString36` | LocationId is location_id: the id of the Location to change. |
| `Patch` | `ocpi230http.Patch[types.Location]` | Patch holds the fields of the Location that change. |

## PutConnectorFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: "Country code of the CPO requesting this PUT to the eMSP system." |
| `PartyId` | `types.CiString3` | PartyId is party_id: "Party ID (Provider ID) of the CPO requesting this PUT to the eMSP system." |
| `LocationId` | `types.CiString36` | LocationId is location_id: the Location "of which an EVSE or Connector object is pushed." |
| `EvseUid` | `types.CiString36` | EvseUid is evse_uid: "Evse.uid, required when an EVSE or Connector object is pushed." |
| `Connector` | `types.Connector` | Connector is the "New Connector object, or Connector object to replace." Its id is the parameter connector_id. |

## PutEVSEFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code: "Country code of the CPO requesting this PUT to the eMSP system." |
| `PartyId` | `types.CiString3` | PartyId is party_id: "Party ID (Provider ID) of the CPO requesting this PUT to the eMSP system." |
| `LocationId` | `types.CiString36` | LocationId is location_id: the Location "of which an EVSE or Connector object is pushed." |
| `EVSE` | `types.EVSE` | EVSE is the "New EVSE object, or EVSE object to replace." Its uid is the parameter evse_uid. |

## Reference

| Name | What it is |
| --- | --- |
| [`GetClientOwnedObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetClientOwnedObject) | GetClientOwnedObject is the request of a CPO for its own Location, EVSE or Connector, "as it is stored in the eMSP system", on the Receiver Interface. |
| [`NewGetClientOwnedObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetClientOwnedObject) | NewGetClientOwnedObject creates a GetClientOwnedObject. |
| [`GetClientOwnedObjectFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetClientOwnedObjectFields) | GetClientOwnedObjectFields holds the fields of a GetClientOwnedObject. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetList) | GetList is the request for a page of the Locations of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`GetObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetObject) | GetObject is the request for one Location, EVSE or Connector of a CPO, on the Sender Interface. |
| [`NewGetObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetObject) | NewGetObject creates a GetObject. |
| [`GetObjectFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetObjectFields) | GetObjectFields holds the fields of a GetObject. |
| [`PatchConnector`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchConnector) | PatchConnector is the request of a CPO to change fields of a Connector, on the Receiver Interface. |
| [`NewPatchConnector`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPatchConnector) | NewPatchConnector creates a PatchConnector. |
| [`PatchConnectorFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchConnectorFields) | PatchConnectorFields holds the fields of a PatchConnector. |
| [`PatchEVSE`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchEVSE) | PatchEVSE is the request of a CPO to change fields of an EVSE, on the Receiver Interface. |
| [`NewPatchEVSE`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPatchEVSE) | NewPatchEVSE creates a PatchEVSE. |
| [`PatchEVSEFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchEVSEFields) | PatchEVSEFields holds the fields of a PatchEVSE. |
| [`PatchLocation`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchLocation) | PatchLocation is the request of a CPO to change fields of a Location, on the Receiver Interface. |
| [`NewPatchLocation`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPatchLocation) | NewPatchLocation creates a PatchLocation. |
| [`PatchLocationFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PatchLocationFields) | PatchLocationFields holds the fields of a PatchLocation. |
| [`PutConnector`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutConnector) | PutConnector is the request of a CPO to store a new Connector or to replace one, on the Receiver Interface. |
| [`NewPutConnector`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPutConnector) | NewPutConnector creates a PutConnector. |
| [`PutConnectorFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutConnectorFields) | PutConnectorFields holds the fields of a PutConnector. |
| [`PutEVSE`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutEVSE) | PutEVSE is the request of a CPO to store a new EVSE or to replace one, on the Receiver Interface. |
| [`NewPutEVSE`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPutEVSE) | NewPutEVSE creates a PutEVSE. |
| [`PutEVSEFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutEVSEFields) | PutEVSEFields holds the fields of a PutEVSE. |
| [`PutLocation`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutLocation) | PutLocation is the request of a CPO to store a new Location or to replace one, on the Receiver Interface. |
| [`NewPutLocation`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewPutLocation) | NewPutLocation creates a PutLocation. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#Request) | Request is a request of the Locations module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetClientOwnedObject, a PutLocation, a PutEVSE, a PutConnector, a PatchLocation, a PatchEVSE or a PatchConnector. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ParseSender) | ParseSender reads a request to the Sender Interface: a GetList or a GetObject. |
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface with ParseReceiver. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface with ParseSender. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230).
This package is part of [`ocpilocations`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
