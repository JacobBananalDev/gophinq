<p align="center">
  <img src="assets/mascot.png" alt="gophinq mascot" width="160">
</p>

<h1 align="center">gophinq</h1>

<p align="center">An expressive, type-safe Go library inspired by C# LINQ and .NET utility APIs.</p>

## Overview

gophinq aims to bring composable collection operations and useful data transformations to Go, drawing inspiration from C# LINQ and the .NET utility ecosystem while following idiomatic Go practices.

## Project Goals

- Provide type-safe APIs and expressive, fluent composition.
- Favor idiomatic Go and predictable performance.
- Maintain zero external runtime dependencies.
- Support native development across Linux, macOS, and Windows.

## Project Status

gophinq is in its foundation stage. Collection queries and utility APIs are
planned, not implemented. See the [roadmap](docs/roadmap.md) for milestones.

## Development

Install [Go](https://go.dev/dl/) 1.27.5 or later, then clone the repository and
check your toolchain:

```sh
go version
```

Go 1.27 supports generic methods on concrete types, and the standard library
provides `iter.Seq`; both may inform the future query API. Go 1.27.5 is the
project's chosen minimum toolchain version.

Native development targets Linux, macOS, and Windows. An optional Docker Compose
workflow is planned; Docker is not required for native development. There are
no Go packages to build or test yet.

## Documentation

- [Architecture](docs/architecture.md)
- [Roadmap](docs/roadmap.md)
- [Changelog and versioning](CHANGELOG.md)
- [Mascot provenance](assets/README.md)

## Contributing

Contributions are welcome. See the [contribution guidelines](CONTRIBUTING.md)
and [code of conduct](CODE_OF_CONDUCT.md). Report security concerns using the
[security policy](SECURITY.md).

## License

gophinq is licensed under the [MIT License](LICENSE).
