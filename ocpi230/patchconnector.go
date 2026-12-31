package ocpi230

import (
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// PatchConnectorFields holds the fields of a [PatchConnector]. Each one is
// required.
type PatchConnectorFields struct {
	// CountryCode is country_code: the country code of the CPO.
	CountryCode types.CiString2
	// PartyId is party_id: the party ID of the CPO.
	PartyId types.CiString3
	// LocationId is location_id: the id of the Location of the Connector.
	LocationId types.CiString36
	// EvseUid is evse_uid: the uid of the EVSE of the Connector.
	EvseUid types.CiString36
	// ConnectorId is connector_id: the id of the Connector to change.
	ConnectorId types.CiString36
	// Patch holds the fields of the Connector that change.
	Patch ocpi230http.Patch[types.Connector]
}

// PatchConnector is the request of a CPO to change fields of a Connector, on
// the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface, PATCH Method.
type PatchConnector struct{ patch[types.Connector] }

// NewPatchConnector creates a [PatchConnector]. It returns the errors of
// [NewPatchLocation], but of the identifiers in the Patch it checks the id.
func NewPatchConnector(fields PatchConnectorFields) (PatchConnector, error) {
	created, err := newPatch(target{
		owner: request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		path: objectPath{
			locationId: fields.LocationId, evseUid: &fields.EvseUid,
			connectorId: &fields.ConnectorId,
		},
	}, fields.Patch, matchConnectorPatch)

	return PatchConnector{patch: created}, err
}

// EvseUid returns the parameter evse_uid.
func (p PatchConnector) EvseUid() types.CiString36 {
	return valueOf(p.path.evseUid)
}

// ConnectorId returns the parameter connector_id.
func (p PatchConnector) ConnectorId() types.CiString36 {
	return valueOf(p.path.connectorId)
}

// matchConnectorPatch checks the id.
func matchConnectorPatch(named target, body request.Fields) error {
	return request.MatchField(patchSection, request.Field{
		Name: idName, Type: ciString36Type, Value: body.Field(idName),
	}, *named.path.connectorId, types.NewCiString36)
}
