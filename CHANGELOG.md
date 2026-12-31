# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- `ocpi230`: the requests of the Locations module of OCPI 2.3.0 Edition 2, and
  `ParseSender` and `ParseReceiver`, which read them. The package comes from
  `ocpi230messages/locations` v0.1.0, with one later fix: `Unknown` of the PUT
  requests returns a full copy.

### Build System

- The shared Go tooling, the testing policy and the workflows of the OCPI
  engine.
