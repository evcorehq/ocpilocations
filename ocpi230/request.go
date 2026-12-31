package ocpi230

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

// Request is a request of the Locations module. The types of this package
// implement it.
type Request interface {
	// Method returns the HTTP method, such as "GET".
	Method() string
	// URL returns the URL of the request. The endpoint is the URL of the
	// Locations module in the version details of the other platform.
	//
	// It returns a [*types.ValidationError] if the endpoint was never set, or
	// if an identifier is "." or "..": HTTP software removes such a segment,
	// so the request would reach another object. A page parameter that the
	// endpoint has too is also an error.
	URL(endpoint types.URL) (string, error)
	// Body returns the JSON of the body, or nil if the request has none. For a
	// request that was received, it is the JSON as received.
	Body() json.RawMessage

	// sealed keeps the list of types closed, so a type switch can be complete.
	sealed()
}

// Compile-time interface verification.
var (
	_ Request = (*GetList)(nil)
	_ Request = (*GetObject)(nil)
	_ Request = (*GetClientOwnedObject)(nil)
	_ Request = (*PutLocation)(nil)
	_ Request = (*PutEVSE)(nil)
	_ Request = (*PutConnector)(nil)
	_ Request = (*PatchLocation)(nil)
	_ Request = (*PatchEVSE)(nil)
	_ Request = (*PatchConnector)(nil)
)
