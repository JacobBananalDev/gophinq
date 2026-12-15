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

> 🚧 **Early development:** The implemented core API provides lazy query
> construction and composition, slice materialization, element retrieval, and
> quantifier and numeric aggregation operations.
> Additional query operators and utility APIs remain planned.

Follow the [roadmap](docs/roadmap.md), [open issues](https://github.com/JacobBananalDev/gophinq/issues),
and [release milestones](https://github.com/JacobBananalDev/gophinq/milestones)
for current plans and progress.

Native Linux, macOS, and Windows development is intended; compatibility on
each platform is verified only when that platform is tested.

---

## API Overview

The following operations are implemented:

| Operation | Signature | Behavior |
|---|---|---|
| `From` | `func From[T any](source []T) Query[T]` | Creates a lazy query over a slice. |
| `Where` | `func (q Query[T]) Where(predicate func(T) bool) Query[T]` | Lazily keeps values matching the predicate. |
| `Select` | `func (q Query[T]) Select[U any](selector func(T) U) Query[U]` | Lazily projects each value. |
| `SelectMany` | `func (q Query[T]) SelectMany[U any](selector func(T) []U) Query[U]` | Lazily flattens selected slices. |
| `First` | `func (q Query[T]) First() (T, bool)` | Retrieves the first value; stops after a match. |
| `Last` | `func (q Query[T]) Last() (T, bool)` | Retrieves the last value; consumes the sequence. |
| `Single` | `func (q Query[T]) Single() (T, error)` | Requires exactly one value; returns `ErrNoElements` or `ErrMultipleElements` otherwise. |
| `ElementAt` | `func (q Query[T]) ElementAt(index int) (T, bool)` | Retrieves a zero-based index; returns false for negative or out-of-range indexes. |
| `Count` | `func (q Query[T]) Count() int` | Counts all yielded values without materializing the query; returns zero for an empty query. |
| `Sum` | `func Sum[N Number](q Query[N]) N` | Sums numeric values, returning zero when empty and preserving the numeric type. |
| `SumBy` | `func (q Query[T]) SumBy[N Number](selector func(T) N) N` | Sums selected numeric values; calls the selector once per yielded value. |
| `Average` | `func Average[N Number](q Query[N]) (float64, error)` | Returns the arithmetic mean; returns zero and `ErrNoElements` when empty. |
| `AverageBy` | `func (q Query[T]) AverageBy[N Number](selector func(T) N) (float64, error)` | Returns the mean of selected numeric values; calls the selector once per yielded value. |
| `Min` | `func Min[N cmp.Ordered](q Query[N]) (N, bool)` | Returns the smallest ordered value; returns zero and false when empty. |
| `MinBy` | `func (q Query[T]) MinBy[K cmp.Ordered](selector func(T) K) (T, bool)` | Returns the first value with the smallest key; calls the selector once per yielded value. |
| `Max` | `func Max[N cmp.Ordered](q Query[N]) (N, bool)` | Returns the largest ordered value; returns zero and false when empty. |
| `MaxBy` | `func (q Query[T]) MaxBy[K cmp.Ordered](selector func(T) K) (T, bool)` | Returns the first value with the largest key; calls the selector once per yielded value. |
| `Aggregate` | `func (q Query[T]) Aggregate[U any](seed U, accumulator func(U, T) U) U` | Folds values in order; returns the seed for an empty query. |
| `Any` | `func (q Query[T]) Any() bool` | Reports whether the query yields any value. |
| `All` | `func (q Query[T]) All(predicate func(T) bool) bool` | Reports whether every value satisfies the predicate. |
| `Contains` | `func (q Query[T]) Contains(value T, equal func(T, T) bool) bool` | Reports whether a value matches using the supplied equality function. |
| `ToSlice` | `func (q Query[T]) ToSlice() []T` | Eagerly materializes the query; returns nil when empty. |

Sorting, additional numeric aggregation operations, numeric and string
utilities, grouping, and joining are potential future enhancements, not
currently implemented. See the [roadmap](docs/roadmap.md) for project status.

`Number` includes built-in and named integer and floating-point types.
`Sum` and `SumBy` return zero for empty queries and preserve the numeric result
type; integer overflow and floating-point precision follow Go arithmetic for
that type. `SumBy` panics immediately on a nil selector and evaluates a valid
selector once per yielded value during each enumeration.
`Average` and `AverageBy` return `float64` and `ErrNoElements` for empty queries.
Values are converted to `float64` before accumulation; integers above 2^53 may
lose precision, and floating-point accumulation may round or overflow.
`AverageBy` panics immediately on a nil selector.
`Min` and `MinBy` accept ordered values, including strings, and return zero and
false for empty queries. They use `cmp.Compare` ordering: NaN sorts before
non-NaN values and compares equal to NaN. `MinBy` preserves the first value on
equal keys, evaluates its selector once per yielded value, and panics
immediately on a nil selector.
`Max` and `MaxBy` use the same ordering and empty behavior; `MaxBy` likewise
preserves the first value on equal keys and immediately panics on a nil
selector.
`Aggregate` returns its seed for empty queries and supports an accumulator
type different from the source element type. It processes each yielded value
once per enumeration; nil accumulators panic immediately. The accumulator
controls overflow, precision, and any allocations it performs.

## Usage Examples

Individual element operations return a boolean indicating whether a value was
found, except `Single`, which returns an error when the query does not contain
exactly one value:

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/JacobBananalDev/gophinq"
)

func main() {
	values := gophinq.From([]int{1, 2, 3, 4})
	fmt.Println(values.Count())
	first, firstOK := values.First()
	last, lastOK := values.Last()
	third, thirdOK := values.ElementAt(2)
	one, err := gophinq.From([]int{42}).Single()
	fmt.Println(first, firstOK, last, lastOK, third, thirdOK, one, err)
	fmt.Println(gophinq.Sum(values), values.SumBy(func(value int) int { return value * value }))
	average, averageErr := gophinq.Average(values)
	averageBy, averageByErr := values.AverageBy(func(value int) int { return value })
	fmt.Println(average, averageErr, averageBy, averageByErr)
	joined := values.Aggregate("", func(accumulator string, value int) string {
		return accumulator + strconv.Itoa(value)
	})
	fmt.Println(joined)
	minimum, minOK := gophinq.Min(values)
	minimumBy, minByOK := values.MinBy(func(value int) int { return -value })
	maximum, maxOK := gophinq.Max(values)
	maximumBy, maxByOK := values.MaxBy(func(value int) int { return value })
	fmt.Println(minimum, minOK, minimumBy, minByOK, maximum, maxOK, maximumBy, maxByOK)

	anyLarge := values.Where(func(value int) bool { return value > 3 }).Any()
	allPositive := values.All(func(value int) bool { return value > 0 })
	containsThree := values.Contains(3, func(a, b int) bool { return a == b })
	fmt.Println(values.Any(), anyLarge, allPositive, containsThree)

	result := gophinq.From([][]int{{1, 2}, {3, 4}}).
		SelectMany(func(values []int) []int { return values }).
		Where(func(value int) bool { return value%2 == 0 }).
		Select(strconv.Itoa).
		ToSlice()
	fmt.Println(result)
}
```

Output:

```text
4
1 true 4 true 3 true 42 <nil>
10 30
2.5 <nil> 2.5 <nil>
1234
1 true 4 true 4 true 4 true
true true true true
[2 4]
```

For an empty query, `Any` and `Contains` return false and `All` returns true.
`All` and `Contains` panic immediately on nil callbacks, even for empty
queries. `Contains` uses the caller's equality function, including for
non-comparable element types.

Run the allocation-reporting benchmarks with:

```sh
go test -run '^$' -bench . -benchmem ./...
```

Representative element-operation results from Go 1.27.5 on Linux/amd64
(Intel Core Ultra 7 265H). `First` and `Last` use 1,024-element queries,
`Single` uses a one-element query, and `ElementAt` retrieves index 512 from a
1,024-element query:

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `First` | 54.48 | 48 | 2 |
| `Last` | 1,017 | 48 | 2 |
| `Single` | 76.24 | 80 | 3 |
| `ElementAt` | 1,232 | 65 | 3 |

Representative quantifier results on the same Go version and platform use
1,024 zero-valued integers. `Any` stops at the first element, `All` checks
every element, and `Contains` searches unsuccessfully for `1`:

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `Any` | 41.42 | 25 | 2 |
| `All` | 2,350 | 33 | 2 |
| `Contains` | 3,374 | 49 | 2 |

The aggregation benchmarks use the same increasing query of 1,024 integers
from 0 through 1,023. `SumBy`, `AverageBy`, `MinBy`, and `MaxBy` use identity
selectors; `Aggregate` sums with seed zero. Results were measured with Go
1.27.5 on Linux/amd64 (Intel Core Ultra 7 265H):

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `Count` | 1,257 | 32 | 2 |
| `Sum` | 2,733 | 32 | 2 |
| `SumBy` | 3,537 | 40 | 2 |
| `Average` | 4,811 | 48 | 2 |
| `AverageBy` | 5,058 | 64 | 2 |
| `Min` | 2,960 | 48 | 2 |
| `MinBy` | 4,754 | 65 | 3 |
| `Max` | 2,746 | 48 | 2 |
| `MaxBy` | 4,498 | 65 | 3 |
| `Aggregate` | 3,348 | 40 | 2 |

Benchmark results depend on the machine and Go version; run the command above
to measure your environment.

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
[Git](https://git-scm.com/). An optional pinned Nix environment provides Go,
YSH, Git, security tools, Delve, AWK, and a C compiler:

```sh
./scripts/shell.sh
./run.ysh
```

Install Nix using its [official instructions](https://nix.dev/install-nix), or
run `./scripts/provision-nix.sh` for an explicitly confirmed Nix 2.36.1
installation on supported platforms.
Provisioning can make system-wide changes. The launcher does not install Nix;
entering the shell may download or build pinned Nix packages but does not
download Go modules. As an alternative, run the following
from the repository root:

```sh
nix --extra-experimental-features 'nix-command flakes' develop --no-update-lock-file
```

Exit the shell with `exit`. Updating Nixpkgs requires explicitly changing the
revision in `flake.nix` and updating `flake.lock`. Nix is optional when tools
are installed manually. The Nix environments target Linux, macOS, and WSL 2;
native Windows users can still use native Go commands. Nixpkgs 26.05 is the
last release supporting Intel macOS; Nix 2.36 does not support that platform.
Platform definitions are not evidence of testing on every platform.
For a Git-backed flake, new flake files must be added to the Git index before
Nix can see them.

The task entry point is `./run.ysh`, which requires
[YSH](https://www.oilshell.org/) 0.37.0. Run it without arguments to list tasks, or use
`./run.ysh bench --help` for task-specific help.

`fmt` modifies Go files; `fmt --check` checks without modifying them.
Native Go commands remain available, including `gofmt -l .`, `go build ./...`,
`go test ./...`, `go vet ./...`, and `go mod verify`. Run benchmarks separately
with `./run.ysh bench`. To prepare Go dependencies explicitly, use
`./run.ysh setup` or `go mod download`.

### Security tools

`lint` runs `go vet`; `vuln` runs gosec and govulncheck. The scanner versions are
pinned in `go.mod` as Go tools and provided as executables by the Nix shell.
Without Nix, install the pinned executables explicitly:

```sh
go install github.com/securego/gosec/v2/cmd/gosec@v2.30.0
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
```

Ensure the Go binary directory is on `PATH`.
The Nix environment overrides Nixpkgs 26.05's older gosec, govulncheck, and
Delve packages to match the versions in `go.mod`, building them with Go 1.27.
The unmodified gosec 2.26.1 failed to analyze this Go 1.27 project; gosec
2.30.0 resolves that failure. Both the Nix tool overrides and Go module pins
must be updated deliberately when changing these versions.

The scanner subprocesses do not download missing modules or toolchains.
`vuln` refuses to run when `GOSEC_AI_*` variables are set. Govulncheck uses
the Go vulnerability database, which normally requires network access.

### Git hooks

Install the optional repository-local hooks with `./run.ysh hooks-install` and
remove them with `./run.ysh hooks-uninstall`. Installation refuses to override
existing hook configuration or custom hooks. Hooks require YSH and the tools
above on `PATH`; enter the Nix shell before committing if using Nix.

Pre-commit checks staged whitespace and portable filenames, then runs
`fmt --check`, `lint`, `unit-test`, and `vuln` against an isolated index
snapshot. Unstaged edits are not validated or changed. Newly added non-ASCII
names are rejected unless `git config --local hooks.allownonascii true` is set;
Windows-incompatible names remain disallowed. Staged symlinks and submodules
are not supported in the snapshot. No dependencies are installed automatically.
Post-commit reports the commit and status; post-checkout reports the environment
on branch checkouts.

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
