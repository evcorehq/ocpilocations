// Package ocpi230 has the HTTP requests of the Locations module of OCPI 2.3.0
// Edition 2: their method, URL, headers and body.
//
// The package is in development. It has each request of the module. The
// responses come next.
//
// # Sending
//
// Create a request, for example with [NewPutEVSE]. [NewHTTPRequest] joins it
// with the endpoint URL, from the version details of the other platform, the
// credentials token and the [Headers]. Send the result with any http.Client.
// Check first that the endpoint URL has the scheme "https", because the request
// holds the token.
//
// # Receiving
//
// [ReadSenderRequest] reads an HTTP request to the Sender Interface, and
// [ReadReceiverRequest] one to the Receiver Interface. They return one of the
// types of this package, so use a type switch. There is a function for each
// interface, because the same path means a different thing on each.
//
// Before that, check the token of ocpi230http.ParseAuthorization, and read the
// headers with [ParseHeaders]. They are separate, because each fault needs
// another answer.
//
// [ParseSender] and [ParseReceiver] do the same for a program that has the
// method, the path and the body, but no http.Request.
//
// # PATCH
//
// The body of a PATCH holds only the fields that change. Its Patch method
// returns them, and Apply of ocpi230http.Patch puts them on the stored
// object. If the object is not stored, the other platform "should do a PUT".
//
// # Parents
//
// When a PUT or a PATCH holds an EVSE or a Connector, "the Receiver SHALL also
// set the new last_updated value on the parent" objects. This package does not
// do that, because it needs the stored Location.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230http.ErrUnknownRequest or ocpi230http.ErrMethodNotAllowed. A
// body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. A PUT
// compares its URL with the object only when the body is valid.
//
// [ReadReceiverRequest] also returns the error of a body that it cannot read,
// such as an *http.MaxBytesError. That error comes alone, because without the
// body the request is not checked.
package ocpi230
