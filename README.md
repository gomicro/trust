# Trust

[![Build](https://github.com/gomicro/trust/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/gomicro/trust/actions/workflows/build.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/gomicro/trust.svg)](https://pkg.go.dev/github.com/gomicro/trust)
[![Release](https://img.shields.io/github/v/release/gomicro/trust)](https://github.com/gomicro/trust/releases/latest)
[![License](https://img.shields.io/github/license/gomicro/trust)](LICENSE.md)

Trust provides an in-memory CA certificate pool for Go applications running in
scratch containers.

## Primary Use Case

Scratch containers do not include a system CA bundle. Trust lets applications
verify TLS connections using a bundled certificate pool, with the option to
add trusted certificates from PEM files.

## Usage

See the API documentation for examples: [GoDoc](https://pkg.go.dev/github.com/gomicro/trust)
