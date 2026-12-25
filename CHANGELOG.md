# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- Linux packages, as `.deb` and `.rpm` for amd64 and arm64. One install runs
  the OCPP core, the OCPP gateway and the CSMS, for stations of OCPP 1.6 and
  2.0.1.
- PostgreSQL 19 in the package, so one install needs nothing else on the host.
  A database of your own still works: set `OCPP_DATABASE_URL`.
- `csms`: the CSMS. It keeps the tokens in PostgreSQL, and tells the engine
  which ones may charge. `sudo evcore-csms token` adds, blocks, lists and
  removes them.
- A web site on `127.0.0.1:8081`, with one page for now.
  `EVCORE_WEB_LISTEN_ADDRESS` sets its address.

[Unreleased]: https://github.com/evcorehq/evcore/commits/main
