package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// put is a PUT request with the object T, the part that every PUT request
// shares.
type put[T ocpi230http.Object] struct {
	target

	object ocpi230http.Decoded[T]
	body   json.RawMessage
}

// newPut creates a put for the object that path names.
func newPut[T ocpi230http.Object](
	party request.Owner, path objectPath, object T,
) (put[T], error) {
	named := target{owner: party, path: path}

	err := request.Require(putSection, named.parameters()...)
	if err != nil {
		return put[T]{}, err
	}

	body, err := ocpi230http.Encode(object)
	if err != nil {
		return put[T]{}, err
	}

	return put[T]{
		target: named, body: body,
		object: ocpi230http.Decoded[T]{Value: object, Unknown: nil},
	}, nil
}

// Method returns "PUT".
func (put[T]) Method() string { return http.MethodPut }

// Body returns the JSON of the object. For a request that was received, it is
// the JSON as received.
func (p put[T]) Body() json.RawMessage { return slices.Clone(p.body) }

// Unknown returns the fields of a received body that the spec does not name.
func (p put[T]) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// PutLocation is the request of a CPO to store a new Location or to replace
// one, on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PUT Method.
type PutLocation struct{ put[types.Location] }

// NewPutLocation creates a [PutLocation]. The parameters of the URL come from
// the Location, because each one "SHALL be the same value".
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that is empty, which wraps [types.ErrEmptyValue].
func NewPutLocation(location types.Location) (PutLocation, error) {
	created, err := newPut(
		ownerOf(location),
		objectPath{
			locationId: location.Id(), evseUid: nil, connectorId: nil,
		},
		location,
	)

	return PutLocation{put: created}, err
}

// Location returns the Location in the body.
func (p PutLocation) Location() types.Location { return p.object.Value }

// PutEVSEFields holds the fields of a [PutEVSE]. Each one is required.
type PutEVSEFields struct {
	// CountryCode is country_code: "Country code of the CPO requesting this PUT
	// to the eMSP system."
	CountryCode types.CiString2
	// PartyId is party_id: "Party ID (Provider ID) of the CPO requesting this
	// PUT to the eMSP system."
	PartyId types.CiString3
	// LocationId is location_id: the Location "of which an EVSE or Connector
	// object is pushed."
	LocationId types.CiString36
	// EVSE is the "New EVSE object, or EVSE object to replace." Its uid is the
	// parameter evse_uid.
	EVSE types.EVSE
}

// PutEVSE is the request of a CPO to store a new EVSE or to replace one, on the
// Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PUT Method.
type PutEVSE struct{ put[types.EVSE] }

// NewPutEVSE creates a [PutEVSE]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewPutEVSE(fields PutEVSEFields) (PutEVSE, error) {
	created, err := newPut(
		request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		objectPath{
			locationId: fields.LocationId, evseUid: new(fields.EVSE.Uid()),
			connectorId: nil,
		},
		fields.EVSE,
	)

	return PutEVSE{put: created}, err
}

// EvseUid returns the parameter evse_uid.
func (p PutEVSE) EvseUid() types.CiString36 {
	return valueOf(p.path.evseUid)
}

// EVSE returns the EVSE in the body.
func (p PutEVSE) EVSE() types.EVSE { return p.object.Value }

// PutConnectorFields holds the fields of a [PutConnector]. Each one is
// required.
type PutConnectorFields struct {
	// CountryCode is country_code: "Country code of the CPO requesting this PUT
	// to the eMSP system."
	CountryCode types.CiString2
	// PartyId is party_id: "Party ID (Provider ID) of the CPO requesting this
	// PUT to the eMSP system."
	PartyId types.CiString3
	// LocationId is location_id: the Location "of which an EVSE or Connector
	// object is pushed."
	LocationId types.CiString36
	// EvseUid is evse_uid: "Evse.uid, required when an EVSE or Connector object
	// is pushed."
	EvseUid types.CiString36
	// Connector is the "New Connector object, or Connector object to replace."
	// Its id is the parameter connector_id.
	Connector types.Connector
}

// PutConnector is the request of a CPO to store a new Connector or to replace
// one, on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PUT Method.
type PutConnector struct{ put[types.Connector] }

// NewPutConnector creates a [PutConnector]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewPutConnector(fields PutConnectorFields) (PutConnector, error) {
	created, err := newPut(
		request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		objectPath{
			locationId: fields.LocationId, evseUid: &fields.EvseUid,
			connectorId: new(fields.Connector.Id()),
		},
		fields.Connector,
	)

	return PutConnector{put: created}, err
}

// EvseUid returns the parameter evse_uid.
func (p PutConnector) EvseUid() types.CiString36 {
	return valueOf(p.path.evseUid)
}

// ConnectorId returns the parameter connector_id.
func (p PutConnector) ConnectorId() types.CiString36 {
	return valueOf(p.path.connectorId)
}

// Connector returns the Connector in the body.
func (p PutConnector) Connector() types.Connector { return p.object.Value }

// valueOf returns the identifier id, or an empty one if id is nil, as in the
// zero value of a request.
func valueOf(id *types.CiString36) types.CiString36 {
	if id == nil {
		return types.CiString36{}
	}

	return *id
}

// ownerOf returns the owner of the Location.
func ownerOf(location types.Location) request.Owner {
	return request.Owner{
		CountryCode: location.CountryCode(), PartyId: location.PartyId(),
	}
}

// matchLocation returns an error for each parameter that is not the same in
// the Location.
func matchLocation(
	party request.Owner, path objectPath, location types.Location,
) error {
	return errors.Join(
		party.Match(putSection, ownerOf(location)),
		request.Match(
			idName, ciString36Type, putSection, path.locationId, location.Id(),
		),
	)
}

// matchEVSE returns an error if evse_uid is not the uid of the EVSE.
func matchEVSE(_ request.Owner, path objectPath, evse types.EVSE) error {
	return request.Match(
		uidName, ciString36Type, putSection, *path.evseUid, evse.Uid(),
	)
}

// matchConnector returns an error if connector_id is not the id of the
// Connector.
func matchConnector(
	_ request.Owner, path objectPath, connector types.Connector,
) error {
	return request.Match(
		idName, ciString36Type, putSection, *path.connectorId, connector.Id(),
	)
}

// readPut creates a put from a request that was received. The match function
// compares the URL with the object.
func readPut[T ocpi230http.Object](
	segments []string,
	body json.RawMessage,
	match func(party request.Owner, path objectPath, object T) error,
) (put[T], error) {
	party, ownerErr := request.ReadOwner(putSection, segments)
	path, pathErr := readObjectPath(
		putSection, segments[request.OwnerSegments:],
	)
	object, bodyErr := ocpi230http.Decode[T](body)

	// Without an object there is nothing to compare.
	var matchErr error
	if bodyErr == nil {
		matchErr = match(party, path, object.Value)
	}

	err := errors.Join(ownerErr, pathErr, bodyErr, matchErr)
	if err != nil {
		return put[T]{}, err
	}

	return put[T]{
		target: target{owner: party, path: path},
		object: object, body: slices.Clone(body),
	}, nil
}
