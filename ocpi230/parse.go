package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// ParseSender reads a request to the Sender Interface: a [GetList] or a
// [GetObject].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. The query is that of the
// URL.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path has more than three
//     segments.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseSender(method, path string, query url.Values) (Request, error) {
	segments := request.Segments(path)

	if len(segments) > connectorSegments {
		return nil, ocpi230http.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return nil, ocpi230http.ErrMethodNotAllowed
	}

	if len(segments) == noSegments {
		page, err := ocpi230http.ParsePageRequest(query)

		return resultOf(NewGetList(page), err)
	}

	object, err := readObjectPath(getObjectSection, segments)

	return resultOf(GetObject{get: get{}, path: object}, err)
}

// ParseReceiver reads a request to the Receiver Interface: a
// [GetClientOwnedObject], a [PutLocation], a [PutEVSE], a [PutConnector], a
// [PatchLocation], a [PatchEVSE] or a [PatchConnector].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. A GET request has no
// body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path does not have three, four
//     or five segments.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET, PUT or
//     PATCH.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong. A
// country_code, a party_id or an identifier in the body that is not the same as
// in the URL is wrong. The case makes no difference. The other fields of a
// PATCH are not checked here: Apply does that.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ParseReceiver(
	method, path string, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)
	objectSegments := len(segments) - request.OwnerSegments

	if objectSegments < locationSegments ||
		objectSegments > connectorSegments {
		return nil, ocpi230http.ErrUnknownRequest
	}

	switch method {
	case http.MethodGet:
		return readGetClientOwnedObject(segments)
	case http.MethodPut:
		return readPutRequest(objectSegments, segments, body)
	case http.MethodPatch:
		return readPatchRequest(objectSegments, segments, body)
	default:
		return nil, ocpi230http.ErrMethodNotAllowed
	}
}

// readGetClientOwnedObject reads a GET request to the Receiver Interface.
//
//nolint:ireturn // ParseReceiver returns the interface.
func readGetClientOwnedObject(segments []string) (Request, error) {
	party, ownerErr := request.ReadOwner(getOwnedSection, segments)
	path, pathErr := readObjectPath(
		getOwnedSection, segments[request.OwnerSegments:],
	)

	return resultOf(GetClientOwnedObject{
		GetObject: GetObject{get: get{}, path: path}, owner: party,
	}, errors.Join(ownerErr, pathErr))
}

// readPutRequest reads a PUT request. The number of segments after the owner
// decides the class of the object.
//
//nolint:ireturn // ParseReceiver returns the interface.
func readPutRequest(
	objectSegments int, segments []string, body json.RawMessage,
) (Request, error) {
	switch objectSegments {
	case locationSegments:
		found, err := readPut(segments, body, matchLocation)

		return resultOf(PutLocation{put: found}, err)
	case evseSegments:
		found, err := readPut(segments, body, matchEVSE)

		return resultOf(PutEVSE{put: found}, err)
	default:
		found, err := readPut(segments, body, matchConnector)

		return resultOf(PutConnector{put: found}, err)
	}
}

// readPatchRequest reads a PATCH request. The number of segments after the
// owner decides the class of the object.
//
//nolint:ireturn // ParseReceiver returns the interface.
func readPatchRequest(
	objectSegments int, segments []string, body json.RawMessage,
) (Request, error) {
	switch objectSegments {
	case locationSegments:
		found, err := readPatch[types.Location](
			segments, body, matchLocationPatch,
		)

		return resultOf(PatchLocation{patch: found}, err)
	case evseSegments:
		found, err := readPatch[types.EVSE](segments, body, matchEVSEPatch)

		return resultOf(PatchEVSE{patch: found}, err)
	default:
		found, err := readPatch[types.Connector](
			segments, body, matchConnectorPatch,
		)

		return resultOf(PatchConnector{patch: found}, err)
	}
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseSender and ParseReceiver return the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
