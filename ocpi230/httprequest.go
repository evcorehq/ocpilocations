package ocpi230

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const requestFormatSection = "Transport and format, Request format"

// HTTPRequestFields holds the parts of an HTTP request. Each one is required.
type HTTPRequestFields struct {
	// Endpoint is the URL of the Locations module in the version details of the
	// other platform. Check first that its scheme is "https": the request
	// holds the token, and [NewHTTPRequest] accepts any scheme.
	Endpoint types.URL
	// Token is the credentials token that the other platform gave.
	Token ocpi230http.CredentialsToken
	// Headers holds the message IDs and the parties.
	Headers Headers
	// Request is the request, for example a [PutEVSE].
	Request Request
}

// NewHTTPRequest creates the complete HTTP request: the method, the URL, the
// headers and the body. Send it with any [http.Client].
//
// The spec protects the interfaces "with SSL", but this function does not check
// the scheme of the endpoint URL. With "http", anyone on the network can read
// the token.
//
// It returns an error that joins one [*types.ValidationError] for each fault: a
// Request, a token or an ID that was never set, and those of the URL. See
// [Request].
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Request format.
func NewHTTPRequest(
	ctx context.Context, fields HTTPRequestFields,
) (*http.Request, error) {
	if fields.Request == nil {
		return nil, missing("request", "Request", requestFormatSection)
	}

	var tokenErr error
	if fields.Token.Value() == noText {
		tokenErr = missing(
			"Authorization", "credentials token",
			"Transport and format, Authorization header",
		)
	}

	address, urlErr := fields.Request.URL(fields.Endpoint)

	err := errors.Join(tokenErr, fields.Headers.check(), urlErr)
	if err != nil {
		return nil, err
	}

	body := fields.Request.Body()

	created, err := http.NewRequestWithContext(
		ctx, fields.Request.Method(), address, bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("create the HTTP request: %w", err)
	}

	fields.Token.WriteAuthorization(created.Header)
	fields.Headers.write(created.Header)

	if body != nil {
		created.Header.Set(contentTypeHeader, jsonMediaType)
	}

	return created, nil
}

// ReadSenderRequest reads an HTTP request to the Sender Interface. The URL of
// received must hold only the part after the endpoint URL, which
// [http.StripPrefix] gives.
//
// It returns the errors of [ParseSender]. A list request with a query that is
// not valid, such as "date_from=%zz", also gives a [*types.ValidationError].
// Without that error the list would have no filter. It does not read the
// headers: [ParseHeaders] and [ocpi230http.ParseAuthorization] do.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Sender Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ReadSenderRequest(received *http.Request) (Request, error) {
	path := received.URL.EscapedPath()

	var queryErr error
	if received.Method == http.MethodGet &&
		len(request.Segments(path)) == noSegments {
		queryErr = checkQuery(received.URL.RawQuery)
	}

	found, err := ParseSender(received.Method, path, received.URL.Query())

	return resultOf(found, errors.Join(queryErr, err))
}

// checkQuery returns an error if query is not valid. [url.URL.Query] leaves out
// each parameter that is not valid.
func checkQuery(query string) error {
	_, err := url.ParseQuery(query)
	if err == nil {
		return nil
	}

	// err is left out, because its text holds a part of the value.
	return &types.ValidationError{
		Field: "query", Type: "URL query", Value: query,
		Rule:    "each parameter must be valid in a URL",
		Section: "Transport and format, Paginated Request",
		Err:     types.ErrInvalidValue,
	}
}

// ReadReceiverRequest reads an HTTP request to the Receiver Interface. The URL
// of received must hold only the part after the endpoint URL, which
// [http.StripPrefix] gives.
//
// It reads the whole body, except for a GET request, which has none. Limit its
// size first, with [http.MaxBytesReader].
//
// It returns the errors of [ParseReceiver]. If the body cannot be read, it
// returns only an error that wraps that of the body, for example a
// [*http.MaxBytesError].
//
// A PUT or a PATCH without the Content-Type "application/json" gives a
// [*types.ValidationError]: the spec says that it "SHALL be set". This function
// does not read the other headers: [ParseHeaders] and
// [ocpi230http.ParseAuthorization] do.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Receiver Interface.
//
//nolint:ireturn // The path and the method decide the type.
func ReadReceiverRequest(received *http.Request) (Request, error) {
	var (
		body    json.RawMessage
		typeErr error
	)

	if received.Method == http.MethodPut ||
		received.Method == http.MethodPatch {
		var err error

		body, err = io.ReadAll(received.Body)
		if err != nil {
			return nil, fmt.Errorf("read the body: %w", err)
		}

		typeErr = checkContentType(received.Header, requestFormatSection)
	}

	found, err := ParseReceiver(
		received.Method, received.URL.EscapedPath(), body,
	)

	return resultOf(found, errors.Join(err, typeErr))
}
