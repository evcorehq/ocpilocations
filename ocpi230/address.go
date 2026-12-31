package ocpi230

import (
	"errors"
	"slices"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	locationIdName  = "location_id"
	evseUidName     = "evse_uid"
	connectorIdName = "connector_id"
	idName          = "id"
	uidName         = "uid"

	ciString36Type = "CiString(36)"

	getObjectSection = "Locations, GET Object: Request Parameters"
	getOwnedSection  = "Locations, Receiver Interface, GET Method"
	putSection       = "Locations, Receiver Interface, PUT Method"
	patchSection     = "Locations, Receiver Interface, PATCH Method"

	// noSegments is the number of segments of the path of a list.
	noSegments = 0
	// locationSegments, evseSegments and connectorSegments are the numbers of
	// segments after the owner that name each object.
	locationSegments  = 1
	evseSegments      = 2
	connectorSegments = 3
)

// target is the object that a PUT or a PATCH request changes.
type target struct {
	owner request.Owner
	path  objectPath
}

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.parameters(), nil)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// LocationId returns the parameter location_id.
func (t target) LocationId() types.CiString36 { return t.path.locationId }

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return slices.Concat(t.owner.Parameters(), t.path.parameters())
}

func (target) sealed() {}

// objectPath names a Location, an EVSE or a Connector.
type objectPath struct {
	locationId  types.CiString36
	evseUid     *types.CiString36
	connectorId *types.CiString36
}

// newObjectPath creates an objectPath from the parameters of a request. A
// Connector needs an EVSE.
func newObjectPath(
	section string,
	locationId types.CiString36,
	evseUid, connectorId *types.CiString36,
) (objectPath, error) {
	path := objectPath{
		locationId: locationId, evseUid: evseUid, connectorId: connectorId,
	}
	parameters := path.parameters()

	if connectorId != nil && evseUid == nil {
		parameters = append(parameters, idParameter(evseUidName, ""))
	}

	err := request.Require(section, parameters...)
	if err != nil {
		return objectPath{}, err
	}

	// The copies share no memory with the caller.
	path.evseUid = copyPointer(evseUid)
	path.connectorId = copyPointer(connectorId)

	return path, nil
}

// readObjectPath returns the objectPath in segments, which are one to three.
func readObjectPath(section string, segments []string) (objectPath, error) {
	var found objectPath

	errs := make([]error, len(segments))

	names := []string{locationIdName, evseUidName, connectorIdName}

	for index, segment := range segments {
		value, err := request.Read(
			section, idParameter(names[index], segment), types.NewCiString36,
		)
		errs[index] = err

		switch names[index] {
		case locationIdName:
			found.locationId = value
		case evseUidName:
			found.evseUid = &value
		default:
			found.connectorId = &value
		}
	}

	return found, errors.Join(errs...)
}

// parameters returns the segments that name the object.
func (p objectPath) parameters() []request.Parameter {
	found := []request.Parameter{
		idParameter(locationIdName, p.locationId.Value()),
	}

	if p.evseUid != nil {
		found = append(found, idParameter(evseUidName, p.evseUid.Value()))
	}

	if p.connectorId != nil {
		found = append(
			found, idParameter(connectorIdName, p.connectorId.Value()),
		)
	}

	return found
}

// idParameter returns the parameter name, a CiString(36).
func idParameter(name, value string) request.Parameter {
	return request.Parameter{Name: name, Type: ciString36Type, Value: value}
}

// copyPointer returns a pointer to a copy of *value, or nil if value is nil.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
