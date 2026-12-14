<p align="center">
  <img src="assets/mascot.png" alt="gophinq mascot" width="128">
</p>

<h1 align="center">gophinq</h1>

<p align="center"><strong>Expressive, type-safe collection queries for Go.</strong></p>

<p align="center">
  Inspired by C# LINQ and .NET utilities, built with idiomatic Go.
</p>

<p align="center">
  <a href="https://go.dev/doc/go1.27"><img src="https://img.shields.io/badge/Go-1.27.5%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27.5 or later"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-8A2BE2" alt="MIT License"></a>
  <a href="https://github.com/JacobBananalDev/gophinq/milestones"><img src="https://img.shields.io/badge/Milestone-v0.1.0-6F42C1" alt="Milestone v0.1.0"></a>
</p>

---

## About

gophinq is an open-source Go library project for expressive, composable
collection operations and data transformations. It aims to bring familiar
query patterns to Go while preserving compile-time type safety, predictable
behavior, and idiomatic APIs.

## Project Status

> 🚧 **Early development:** The project foundation and core query architecture
> are documented. Collection query APIs are not implemented or available yet.

Follow the [roadmap](docs/roadmap.md), [open issues](https://github.com/JacobBananalDev/gophinq/issues),
and [release milestones](https://github.com/JacobBananalDev/gophinq/milestones)
for current plans and progress.

Native Linux, macOS, and Windows development is intended; compatibility on
each platform is verified only when that platform is tested.

---

## Design Principles

- 🧬 Compile-time type safety and expressive composition.
- 🪶 Idiomatic Go with predictable performance and minimal allocations.
- 🔄 Lazy evaluation and non-mutating operations where appropriate.
- 📦 Zero external runtime dependencies.
- 🌍 Native Linux, macOS, and Windows support as a compatibility goal.

See the [architecture](docs/architecture.md) for approved design decisions.

---

## Development

Development requires [Go](https://go.dev/dl/) 1.27.5 or later and
[Git](https://git-scm.com/). Library packages have not been implemented yet,
so package-level build and test commands are not applicable at this stage.

## Documentation

- [Architecture](docs/architecture.md)
- [Roadmap](docs/roadmap.md)
- [Changelog and versioning](CHANGELOG.md)
- [Mascot provenance](assets/README.md)

---

## Contributing

Contributions are welcome. See the [contribution guidelines](CONTRIBUTING.md)
and [code of conduct](CODE_OF_CONDUCT.md). Report security concerns using the
[security policy](SECURITY.md).

## License

Released under the [MIT License](LICENSE).
