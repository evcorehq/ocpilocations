# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Documentation

- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

## [v0.2.0] - 2026-12-31

### ⚠ BREAKING CHANGES

- The HTTP code that all modules share is now in the package `message` of
  `ocpi230http`. Use `message.NewRequest` for `ocpi230.NewHTTPRequest`,
  `message.ListIn` for `Response.Locations`, and the same names in `message` for
  `Headers`, `ParseHeaders`, `Response`, `NewListResponse`, `NewObjectResponse`,
  `ReadResponse`, `ObjectIn` and `ErrNoSuccess`. `HTTPRequestFields` is
  `message.RequestFields`, `ObjectResponseFields` is
  `message.ObjectResponseFields`, and `ListResponseFields` is
  `message.ListResponseFields[types.Location]`, with `Objects` for `Locations`.
- `ocpi230.ReadSenderRequest` and `ocpi230.ReadReceiverRequest` refuse a query
  that is not valid for each request, not only for a list.

### Documentation

- The guides name the test levels that each command runs, the level of an
  example, the lint rules that are off, and what a release needs.

### Build System

- The module needs `ocpi230http` v0.5.0, the first release with the package
  `message`.
- CI finishes the run of every push to `main`. After a force push, the API check
  compares with the commit that was replaced, not with the new one.
- `make format` wraps lines at 80 columns, the limit of `make lint`.
- `make api-diff` ignores a local `go.work`.
- `scripts/release.sh` checks the exact tag on origin, and the Release workflow does
  not create a tag that is missing.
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

[Unreleased]: https://github.com/evcorehq/ocpilocations/compare/v0.2.0...HEAD
[v0.2.0]: https://github.com/evcorehq/ocpilocations/releases/tag/v0.2.0
[v0.1.0]: https://github.com/evcorehq/ocpilocations/releases/tag/v0.1.0
