# ocpi230

```go
import "github.com/evcorehq/ocpilocations/ocpi230"
```

Package ocpi230 has the HTTP messages of the Locations module of OCPI 2.3.0
Edition 2: each request and each response, with its method, URL, headers and
body.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Responses)
- [PATCH](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-PATCH)
- [Parents](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Parents)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#hdr-Errors)

## Example

An eMSP asks a CPO for one Location.

```go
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
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/locations/LOC1
Token ZXhhbXBsZS10b2tlbg==
request-1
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

## HTTPRequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Endpoint` | `types.URL` | Endpoint is the URL of the Locations module in the version details of the other platform. Check first that its scheme is "https": the request holds the token, and [NewHTTPRequest] accepts any scheme. |
| `Token` | `ocpi230http.CredentialsToken` | Token is the credentials token that the other platform gave. |
| `Headers` | `Headers` | Headers holds the message IDs and the parties. |
| `Request` | `Request` | Request is the request, for example a [PutEVSE]. |

## ListResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Headers` | `Headers` | Headers holds the message IDs and the parties, required. |
| `Page` | `ocpi230http.PageResponse` | Page holds the headers of the page. TotalCount and Limit are required. Next is required on every page but the last. |
| `Locations` | `[]types.Location` | Locations holds the Locations of the page. It can be empty. |
| `Timestamp` | `types.DateTime` | Timestamp is the time of the response, required. |

## ObjectResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Headers` | `Headers` | Headers holds the message IDs and the parties. |
| `Object` | `T` | Object is the object that the request names. |
| `Timestamp` | `types.DateTime` | Timestamp is the time of the response. |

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
| [`NewHTTPRequest`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewHTTPRequest) | NewHTTPRequest creates the complete HTTP request: the method, the URL, the headers and the body. |
| [`ObjectIn`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ObjectIn) | ObjectIn returns the object in the response to a GetObject or a GetClientOwnedObject. |
| [`GetClientOwnedObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetClientOwnedObject) | GetClientOwnedObject is the request of a CPO for its own Location, EVSE or Connector, "as it is stored in the eMSP system", on the Receiver Interface. |
| [`NewGetClientOwnedObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetClientOwnedObject) | NewGetClientOwnedObject creates a GetClientOwnedObject. |
| [`GetClientOwnedObjectFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetClientOwnedObjectFields) | GetClientOwnedObjectFields holds the fields of a GetClientOwnedObject. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetList) | GetList is the request for a page of the Locations of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`GetObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetObject) | GetObject is the request for one Location, EVSE or Connector of a CPO, on the Sender Interface. |
| [`NewGetObject`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewGetObject) | NewGetObject creates a GetObject. |
| [`GetObjectFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#GetObjectFields) | GetObjectFields holds the fields of a GetObject. |
| [`HTTPRequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#HTTPRequestFields) | HTTPRequestFields holds the parts of an HTTP request. |
| [`Headers`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#Headers) | Headers holds the headers that every request and every response of the module has, besides those of the credentials token and of a page. |
| [`ParseHeaders`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ParseHeaders) | ParseHeaders returns the headers of a request or a response. |
| [`ListResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ListResponseFields) | ListResponseFields holds the fields of the response to a GetList. |
| [`ObjectResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ObjectResponseFields) | ObjectResponseFields holds the fields of the response to a GetObject or a GetClientOwnedObject. |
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
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface. |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#Response) | Response is the complete HTTP response to a request of the module. |
| [`NewListResponse`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewListResponse) | NewListResponse creates the response to a GetList, with the HTTP status 200 and the OCPI status 1000. |
| [`NewObjectResponse`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewObjectResponse) | NewObjectResponse creates the response to a GetObject or a GetClientOwnedObject, with the HTTP status 200 and the OCPI status 1000. |
| [`ReadResponse`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ReadResponse) | ReadResponse reads the HTTP response to a request with the headers sent. |
| [`ErrNoSuccess`](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#ErrNoSuccess) | ErrNoSuccess is the error for a response that has no Location, EVSE or Connector, because its HTTP status code is not 2xx or its OCPI status code is not 1xxx. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230).
This package is part of [`ocpilocations`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[NewHTTPRequest]: https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#NewHTTPRequest
[PutEVSE]: https://pkg.go.dev/github.com/evcorehq/ocpilocations/ocpi230#PutEVSE
