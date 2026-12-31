package ocpi230

import (
	"errors"
	"mime"
	"net/http"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	contentTypeHeader = "Content-Type"
	jsonMediaType     = "application/json"
	noText            = ""
)

// Headers holds the headers that every request and every response of the module
// has, besides those of the credentials token and of a page.
type Headers struct {
	// IDs is X-Request-ID and X-Correlation-ID, required.
	IDs ocpi230http.MessageIDs
	// Routing is the four OCPI-to and OCPI-from headers. The spec says when a
	// party can be left out, for example To in an Open Routing Request.
	Routing ocpi230http.Routing
}

// ParseHeaders returns the headers of a request or a response. It joins the
// errors of [ocpi230http.ParseMessageIDs] and [ocpi230http.ParseRouting].
//
// Read the headers of a request before its body, so that an answer to a body
// with a fault can have them too.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Message Routing Headers and
// Unique message IDs.
func ParseHeaders(header http.Header) (Headers, error) {
	ids, idsErr := ocpi230http.ParseMessageIDs(header)
	routing, routingErr := ocpi230http.ParseRouting(header)

	err := errors.Join(idsErr, routingErr)
	if err != nil {
		return Headers{}, err
	}

	return Headers{IDs: ids, Routing: routing}, nil
}

// Reply returns the headers of the response to a request with these headers:
// the same IDs, and the two parties the other way around.
//
// The response to an Open Routing Request then has no From, because the request
// does not name the party that answers. Set it before you send the response.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Overview of
// required/optional routing headers for different scenarios.
func (h Headers) Reply() Headers {
	return Headers{
		IDs: h.IDs,
		Routing: ocpi230http.Routing{
			To: h.Routing.From, From: h.Routing.To,
		},
	}
}

// check returns an error for each ID that was never set.
func (h Headers) check() error {
	_, err := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: h.IDs.RequestId(), CorrelationId: h.IDs.CorrelationId(),
	})

	return err
}

// write sets the headers.
func (h Headers) write(header http.Header) {
	h.IDs.Write(header)
	h.Routing.Write(header)
}

// missing returns the error for a required part of a message that was never
// set.
func missing(field, typeName, section string) error {
	return &types.ValidationError{
		Field: field, Type: typeName, Value: noText,
		Rule: "the value must be set", Section: section,
		Err: types.ErrEmptyValue,
	}
}

// checkContentType returns an error if the header Content-Type is not
// application/json. Parameters, such as a charset, make no difference.
func checkContentType(header http.Header, section string) error {
	value := header.Get(contentTypeHeader)

	mediaType, _, err := mime.ParseMediaType(value)
	if err == nil && mediaType == jsonMediaType {
		return nil
	}

	sentinel := types.ErrInvalidValue
	if value == noText {
		sentinel = types.ErrEmptyValue
	}

	return &types.ValidationError{
		Field: contentTypeHeader, Type: "media type", Value: value,
		Rule:    "the value must be " + jsonMediaType,
		Section: section, Err: sentinel,
	}
}
