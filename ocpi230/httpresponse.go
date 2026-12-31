package ocpi230

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
)

const (
	responseFormatSection = "Transport and format, Response format"
	totalCountHeader      = "X-Total-Count"
	pageLimitHeader       = "X-Limit"
	intType               = "int"
	paginatedSection      = "Transport and format, Paginated Response"
	uniqueIDsSection      = "Transport and format, Unique message IDs"
	httpStatusSection     = "Status codes"

	// firstStatus and lastStatus are the range of the HTTP status codes that
	// end a request.
	firstStatus = 200
	lastStatus  = 599
	// noCount is the lowest number in a header of a page.
	noCount = 0
	// afterSuccess is the first HTTP status code after the range 2xx.
	afterSuccess = 300
)

// ErrNoSuccess is the error for a response that has no Location, EVSE or
// Connector, because its HTTP status code is not 2xx or its OCPI status code is
// not 1xxx. The spec says that its data then "is unspecified". Use [errors.Is]
// to check for it.
var ErrNoSuccess = errors.New("the response does not report success")

// Response is the complete HTTP response to a request of the module.
//
// [NewListResponse] and [NewObjectResponse] create the ones with data. Create
// the others, such as the response to a PUT or an error, from the fields.
type Response struct {
	// HTTPStatus is the HTTP status code. For a PUT the spec advises 201 when
	// the object is new, and 200 when it is not. For a GET of an object that
	// does not exist it advises 404.
	HTTPStatus int
	// Headers holds the message IDs and the parties. [Headers.Reply] gives them
	// from those of the request.
	Headers Headers
	// Page holds the headers of a page. Only the response to a [GetList] has
	// them.
	Page ocpi230http.PageResponse
	// Body is the response format, with the OCPI status code and the data.
	Body ocpi230http.Response
}

// ListResponseFields holds the fields of the response to a [GetList].
type ListResponseFields struct {
	// Headers holds the message IDs and the parties, required.
	Headers Headers
	// Page holds the headers of the page. TotalCount and Limit are required.
	// Next is required on every page but the last.
	Page ocpi230http.PageResponse
	// Locations holds the Locations of the page. It can be empty.
	Locations []types.Location
	// Timestamp is the time of the response, required.
	Timestamp types.DateTime
}

// NewListResponse creates the response to a [GetList], with the HTTP status 200
// and the OCPI status 1000.
//
// It returns an error that joins one [*types.ValidationError] for each fault: a
// TotalCount or a Limit that is not set, which wraps [types.ErrEmptyValue], or
// that is below 0, which wraps [types.ErrInvalidValue], and those of
// [ocpi230http.EncodeList]. [Response.Write] checks the rest.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET List: Response Data.
func NewListResponse(fields ListResponseFields) (Response, error) {
	data, dataErr := ocpi230http.EncodeList(fields.Locations)

	err := errors.Join(
		needCount(totalCountHeader, fields.Page.TotalCount),
		needCount(pageLimitHeader, fields.Page.Limit),
		checkPage(fields.Page), dataErr,
	)
	if err != nil {
		return Response{}, err
	}

	created := successOf(fields.Headers, data, fields.Timestamp)
	created.Page = fields.Page

	return created, nil
}

// needCount returns an error if the header name of a page has no number.
func needCount(name string, count *int) error {
	if count != nil {
		return nil
	}

	return missing(name, intType, paginatedSection)
}

// checkPage returns an error for each number of page that is below 0.
func checkPage(page ocpi230http.PageResponse) error {
	return errors.Join(
		checkCount(totalCountHeader, page.TotalCount),
		checkCount(pageLimitHeader, page.Limit),
	)
}

// checkCount returns an error if the header name of a page has a number below
// 0. A header without a number is no error.
func checkCount(name string, count *int) error {
	if count == nil || *count >= noCount {
		return nil
	}

	return &types.ValidationError{
		Field: name, Type: intType, Value: strconv.Itoa(*count),
		Rule:    "the number must be 0 or more",
		Section: paginatedSection, Err: types.ErrInvalidValue,
	}
}

// ObjectResponseFields holds the fields of the response to a [GetObject] or a
// [GetClientOwnedObject]. Each one is required.
type ObjectResponseFields[T types.Location | types.EVSE |
	types.Connector] struct {
	// Headers holds the message IDs and the parties.
	Headers Headers
	// Object is the object that the request names.
	Object T
	// Timestamp is the time of the response.
	Timestamp types.DateTime
}

// NewObjectResponse creates the response to a [GetObject] or a
// [GetClientOwnedObject], with the HTTP status 200 and the OCPI status 1000. It
// returns the errors of [ocpi230http.Encode]. [Response.Write] checks the rest.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET Object: Response Data.
func NewObjectResponse[T types.Location | types.EVSE | types.Connector](
	fields ObjectResponseFields[T],
) (Response, error) {
	data, err := ocpi230http.Encode(fields.Object)
	if err != nil {
		return Response{}, err
	}

	return successOf(fields.Headers, data, fields.Timestamp), nil
}

// successOf returns the response with data.
func successOf(
	headers Headers, data json.RawMessage, timestamp types.DateTime,
) Response {
	return Response{
		HTTPStatus: http.StatusOK,
		Headers:    headers,
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Body: ocpi230http.Response{
			Data: data, StatusCode: ocpi230http.StatusCodeSuccess,
			StatusMessage: nil, Timestamp: timestamp, Unknown: nil,
		},
	}
}

// Write writes the response: the headers, the HTTP status code and the body.
//
// It returns an error that joins one [*types.ValidationError] for each fault:
// an HTTP status code that is not from 200 to 599 or that allows no body (204,
// 205 and 304), an ID that was never set, a TotalCount or a Limit below 0, and
// those of [ocpi230http.Response.JSON]. It then writes nothing. It also returns
// the error of a writer that fails.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func (r Response) Write(writer http.ResponseWriter) error {
	body, bodyErr := r.Body.JSON()

	err := errors.Join(
		checkStatus(r.HTTPStatus), r.Headers.check(), checkPage(r.Page),
		bodyErr,
	)
	if err != nil {
		return err
	}

	r.Headers.write(writer.Header())
	r.Page.Write(writer.Header())
	writer.Header().Set(contentTypeHeader, jsonMediaType)
	writer.WriteHeader(r.HTTPStatus)

	_, err = writer.Write(body)
	if err != nil {
		return fmt.Errorf("write the body: %w", err)
	}

	return nil
}

// checkStatus returns an error if status cannot end a request with a body. A
// [http.ResponseWriter] panics for some of these numbers.
func checkStatus(status int) error {
	rule := "the number must be from 200 to 599"

	switch status {
	case http.StatusNoContent, http.StatusResetContent,
		http.StatusNotModified:
		rule = "the HTTP status code must allow a body"
	default:
		if firstStatus <= status && status <= lastStatus {
			return nil
		}
	}

	return &types.ValidationError{
		Field: "HTTP status code", Type: intType, Value: strconv.Itoa(status),
		Rule: rule, Section: httpStatusSection, Err: types.ErrInvalidValue,
	}
}

// ReadResponse reads the HTTP response to a request with the headers sent. It
// reads the whole body and does not close it. Limit its size first.
//
// If the body cannot be read, it returns only an error that wraps that of the
// body, for example a [*http.MaxBytesError].
//
// It returns an error that wraps [ocpi230http.ErrInvalidJSON] if the body is
// not valid JSON, as in many errors of a proxy. The HTTP status code of
// received then tells more. For any other fault it returns an error that joins
// one [*types.ValidationError] for each one:
//   - the errors of [ParseHeaders], [ocpi230http.ParsePageResponse] and
//     [ocpi230http.ParseResponse].
//   - a message ID that is not the one of the request: "the response to this
//     request SHALL contain the same ID".
//   - a Content-Type that is not "application/json".
//
// A response that reports an error is no error here. [Response.Locations] and
// [ObjectIn] return [ErrNoSuccess] for it.
//
// Spec: OCPI 2.3.0 Edition 2, Transport and format, Response format.
func ReadResponse(received *http.Response, sent Headers) (Response, error) {
	text, err := io.ReadAll(received.Body)
	if err != nil {
		return Response{}, fmt.Errorf("read the body: %w", err)
	}

	headers, headersErr := ParseHeaders(received.Header)
	page, pageErr := ocpi230http.ParsePageResponse(received.Header)
	body, bodyErr := ocpi230http.ParseResponse(text)

	if headersErr == nil {
		headersErr = checkSameIDs(headers.IDs, sent.IDs)
	}

	err = errors.Join(
		headersErr, pageErr,
		checkContentType(received.Header, responseFormatSection), bodyErr,
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		HTTPStatus: received.StatusCode, Headers: headers, Page: page,
		Body: body,
	}, nil
}

// checkSameIDs returns an error for each ID of a response that is not the one
// of its request.
func checkSameIDs(got, sent ocpi230http.MessageIDs) error {
	return errors.Join(
		checkSameID("X-Request-ID", got.RequestId(), sent.RequestId()),
		checkSameID(
			"X-Correlation-ID", got.CorrelationId(), sent.CorrelationId(),
		),
	)
}

// checkSameID returns an error if got, the ID in the header name, is not sent.
func checkSameID(name, got, sent string) error {
	if got == sent {
		return nil
	}

	return &types.ValidationError{
		Field: name, Type: "String", Value: got,
		Rule:    "the response must have the ID of its request",
		Section: uniqueIDsSection, Err: types.ErrInvalidValue,
	}
}

// Locations returns the Locations in the response to a [GetList]. An item with
// a fault has it in Err, so one bad Location does not cost the others.
//
// It returns [ErrNoSuccess] if the response does not report success, and the
// errors of [ocpi230http.DecodeList] if its data is not a list. Data that is
// missing is an empty list, because the spec lets a list be left out.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET List: Response Data.
func (r Response) Locations() (
	[]ocpi230http.DecodedItem[types.Location], error,
) {
	err := r.checkSuccess()
	if err != nil {
		return nil, err
	}

	return ocpi230http.DecodeList[types.Location](r.Body.Data)
}

// ObjectIn returns the object in the response to a [GetObject] or a
// [GetClientOwnedObject]. T is the class that the request names.
//
// It returns [ErrNoSuccess] if the response does not report success, and the
// errors of [ocpi230http.Decode] if its data is not a T. Data that is missing
// gives a [*types.ValidationError] that wraps [types.ErrEmptyValue].
//
// Spec: OCPI 2.3.0 Edition 2, Locations, GET Object: Response Data.
func ObjectIn[T types.Location | types.EVSE | types.Connector](
	response Response,
) (ocpi230http.Decoded[T], error) {
	err := response.checkSuccess()
	if err != nil {
		return ocpi230http.Decoded[T]{}, err
	}

	if response.Body.Data == nil {
		return ocpi230http.Decoded[T]{}, missing(
			"data", "Object", responseFormatSection,
		)
	}

	return ocpi230http.Decode[T](response.Body.Data)
}

// checkSuccess returns an error if the response does not report success.
func (r Response) checkSuccess() error {
	if r.HTTPStatus < firstStatus || r.HTTPStatus >= afterSuccess ||
		!r.Body.StatusCode.IsSuccess() {
		return fmt.Errorf(
			"%w: HTTP %d, OCPI %s", ErrNoSuccess, r.HTTPStatus,
			r.Body.StatusCode,
		)
	}

	return nil
}
