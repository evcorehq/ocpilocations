# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Build System

- A new major version, such as `/v2`, no longer stops the API check of CI and
  `make api-diff`. They read the old module path from the old commit.
- `scripts/release.sh` and the Release workflow succeed when the other one
  creates the GitHub release first.
- The release notes keep a link whose label and definition differ in case.
- `make pkgsite` runs in the foreground, so it shows why it cannot start.

## [v0.1.0] - 2026-12-31

### Features

- `ocpi230`: the requests of the Locations module of OCPI 2.3.0 Edition 2, and
  `ParseSender` and `ParseReceiver`, which read them. The package comes from
  `ocpi230messages/locations` v0.1.0, with one later fix: `Unknown` of the PUT
  requests returns a full copy.
- `ocpi230.NewHTTPRequest` creates the complete HTTP request, with the credentials
  token, the message IDs, the routing headers and the `Content-Type`.
- `ocpi230.ReadSenderRequest` and `ocpi230.ReadReceiverRequest` read an HTTP
  request. A PUT or a PATCH needs the `Content-Type` `application/json`.
- `ocpi230.ParseHeaders` reads the message IDs and the routing headers, and
  `Headers.Reply` gives those of the response.
- `ocpi230.NewListResponse` and `ocpi230.NewObjectResponse` create the responses
  to a GET, and `Response.Write` writes a response.
- `ocpi230.ReadResponse` reads a response, and checks that it has the message IDs
  of its request. `Response.Locations` and `ocpi230.ObjectIn` return its data.

### Build System

- The shared Go tooling, the testing policy and the workflows of the OCPI
  engine.
- The module needs `ocpi230http` v0.4.0, the first release with the package
  `request`.

[Unreleased]: https://github.com/evcorehq/ocpilocations/compare/v0.1.0...HEAD
[v0.1.0]: https://github.com/evcorehq/ocpilocations/releases/tag/v0.1.0
