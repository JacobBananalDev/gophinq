# Architecture

## Status and Scope

gophinq is a Go library inspired by C# LINQ and .NET utility APIs.

The unreleased core query API implements slice-backed query creation,
filtering, projection, element retrieval, quantifiers, numeric aggregation, and
materialization. Its current query and terminal operations include `From`,
`Where`, `Select`, `SelectMany`, `First`, `Last`, `Single`, `ElementAt`,
`Count`, `Sum`, `SumBy`, `Average`, `AverageBy`, `Min`, `MinBy`, `Max`, `MaxBy`,
`Aggregate`, `Any`, `All`, `Contains`, and `ToSlice`. Additional query
operators and utility APIs remain planned.
GitHub Issues and Milestones track implementation work; see the
[roadmap](roadmap.md) for release goals.

## Architectural Requirements

These requirements describe the project regardless of current implementation:

- Require Go 1.27.5 or later.
- Maintain zero external runtime dependencies.
- Support native Go development on Linux, macOS, and Windows.
- Keep native Go commands available alongside the project task runner.
- Avoid unnecessary development infrastructure or tooling dependencies.
- Prefer idiomatic Go and compile-time type safety.
- Favor non-mutating operations and predictable performance.
- Document exported APIs, including behavior, edge cases, and important costs.
- Preserve public API compatibility after public releases unless a breaking
  change is explicitly approved and documented.

Native Linux, macOS, and Windows support is an intentional compatibility goal,
not a claim that every platform has been tested.

## Engineering Principles

- Prefer idiomatic Go over direct translations of C# APIs.
- Use generics for compile-time type safety and expressive composition.
- Favor lazy evaluation when it is idiomatic and avoids unnecessary work.
- Avoid unnecessary reflection, abstractions, and allocations.
- Use standard Go testing, table-driven tests, and benchmarks where appropriate.
- Preserve native cross-platform behavior without platform-specific runtime
  dependencies.

## Core Query Architecture

The core query API lives in the root `gophinq` package. Its current public API
consists of a concrete generic `Query[T]` type with unexported state and these
operations:

- `func From[T any](source []T) Query[T]`
- `func (q Query[T]) Where(predicate func(T) bool) Query[T]`
- `func (q Query[T]) Select[U any](selector func(T) U) Query[U]`
- `func (q Query[T]) SelectMany[U any](selector func(T) []U) Query[U]`
- `func (q Query[T]) First() (T, bool)`
- `func (q Query[T]) Last() (T, bool)`
- `func (q Query[T]) Single() (T, error)`
- `func (q Query[T]) ElementAt(index int) (T, bool)`
- `func (q Query[T]) Count() int`
- `func Sum[N Number](q Query[N]) N`
- `func (q Query[T]) SumBy[N Number](selector func(T) N) N`
- `func Average[N Number](q Query[N]) (float64, error)`
- `func (q Query[T]) AverageBy[N Number](selector func(T) N) (float64, error)`
- `func Min[N cmp.Ordered](q Query[N]) (N, bool)`
- `func (q Query[T]) MinBy[K cmp.Ordered](selector func(T) K) (T, bool)`
- `func Max[N cmp.Ordered](q Query[N]) (N, bool)`
- `func (q Query[T]) MaxBy[K cmp.Ordered](selector func(T) K) (T, bool)`
- `func (q Query[T]) Aggregate[U any](seed U, accumulator func(U, T) U) U`
- `func (q Query[T]) Any() bool`
- `func (q Query[T]) All(predicate func(T) bool) bool`
- `func (q Query[T]) Contains(value T, equal func(T, T) bool) bool`
- `func (q Query[T]) ToSlice() []T`

`Number` includes named and built-in integer and floating-point types. `Sum`
operates directly on numeric queries; `SumBy` aggregates a numeric selector
result while retaining its type. `Average` and `AverageBy` convert inputs to
`float64` and return `ErrNoElements` when no values are yielded. `Min` and
`MinBy` use `cmp.Ordered` values; the latter returns the source element rather
than its key. `Max` and `MaxBy` use the same ordering and return behavior.
`Aggregate` accepts an accumulator type independent of the source element type.

Internally, `Query[T]` uses the standard-library `iter.Seq[T]` iterator model.
`From` binds the source without traversing or copying it, and `ToSlice`
enumerates the sequence eagerly. Repeated calls to `ToSlice` on a query created
from a slice re-read that slice. The query borrows the source, so changes to
elements in its backing array may be observed; query operations do not mutate
the source. Each materialization has independent slice storage.
Elements are copied by value; referenced data within them may still be shared.

Nil and empty source slices both represent a query with no elements. In keeping
with that behavior, `ToSlice` returns nil when the query yields no elements.
The zero value of `Query[T]` is also an empty query. `From` begins a query,
`Where`, `Select`, and `SelectMany` compose lazy queries, and `First`, `Last`,
`Single`, `ElementAt`, `Count`, `Sum`, `SumBy`, `Average`, `AverageBy`, `Min`,
`MinBy`, `Max`, `MaxBy`, `Aggregate`, `Any`, `All`, `Contains`, and `ToSlice`
are terminal operations.
`First` returns `(T, bool)`, using the zero value and
`false` when no element is yielded; the boolean distinguishes an absent element
from a valid zero-valued element. It signals the iterator to stop after the
first yielded value and uses constant additional space. `Count` consumes the
entire sequence, returns zero for an empty query, and uses constant additional
space without materializing elements; its `int` result follows Go integer
overflow behavior. `Sum` and `SumBy` return the zero value for empty queries,
stream the sequence once, and use constant additional space. Integer overflow
and floating-point precision follow Go arithmetic for the preserved numeric
type. `SumBy` evaluates its selector once per yielded value and panics
immediately if the selector is nil. `Average` and `AverageBy` accumulate
`float64` conversions and divide by the number of yielded values; integral
values above 2^53 may lose precision, while floating-point accumulation can
round or overflow according to IEEE 754. They traverse once without
materializing and use constant auxiliary space. `AverageBy` evaluates its
selector once per yielded value and panics immediately if it is nil. Selectors and
predicates run on each enumeration. `Min`, `MinBy`, `Max`, and `MaxBy` each
traverse the sequence once without materializing it and use constant auxiliary
space. They return the zero value and false for empty queries and use
`cmp.Compare` ordering, which considers NaN less than non-NaN and equal to NaN.
The `By` variants return the first element when keys compare equal, evaluate
their selector once per yielded value, and panic immediately on nil selectors.
`Aggregate` starts from its seed, returns that seed for empty queries, and
invokes its accumulator once per yielded value. It traverses once with
constant auxiliary space, excluding accumulator-controlled work and
allocations; nil accumulators panic immediately, while overflow and precision
are determined by the accumulator. `SelectMany` preserves both source and
inner-slice order; nil and empty inner slices yield no values.

The element-retrieval API favors idiomatic Go results over C#-style exceptions:
`First`, `Last`, and `ElementAt` return `(T, bool)`, while `Single` returns
`(T, error)` so empty and multiple-element queries can be distinguished with
the exported `ErrNoElements` and `ErrMultipleElements` sentinel errors.
`ElementAt` uses zero-based indexing; negative and out-of-range indices return
the zero value and `false`. `OrDefault` variants are unnecessary because callers
can inspect the boolean or supply their own fallback. Predicate variants are
also omitted because they compose with `Where`. These terminal operations do
not materialize the query: `First` stops at the first result, `Last` traverses
all values, `Single` stops upon observing a second value, and `ElementAt` stops
after reaching the requested index. Their constant-space terminal work is
separate from any upstream processing required to produce yielded values.

The quantifiers also enumerate without materialization and use constant
auxiliary space, excluding upstream processing and callback costs. `Any` stops
at the first element; predicate-based checks compose as `Where(predicate).Any()`
rather than accepting an optional predicate. `All` stops at the first false
predicate result, and `Contains` stops at the first match. For nil or empty
source slices and zero-value queries, `Any` and `Contains` return false, while
`All` returns true. `All` and `Contains` reject nil callbacks immediately,
including on empty queries.

`Contains` calls its required equality function as `equal(element, value)`.
This keeps the fluent operation type-safe for all `Query[T any]` element types,
including slices and structs containing slices, without reflection or implicit
runtime comparisons. A variadic predicate for `Any` would add runtime argument
validation; a separate predicate method would expand the API despite existing
`Where` composition. A standalone `Contains[T comparable]` could use `==` for
many types but would be less fluent and can still panic when interface values
contain dynamically non-comparable data. Go's generic methods do not constrain
the receiver's existing `T` to `comparable`, so they do not solve that problem.
The equality callback makes comparison semantics explicit; callback behavior
and costs remain the caller's responsibility.

A possible future iterator-based projection API should treat nil returned
iterators as empty while still rejecting nil selectors immediately. This is not
part of the current slice-based `SelectMany` API.

The concrete type provides compile-time type safety while keeping the initial
abstraction small. Go 1.27 permits methods on concrete types to declare their
own type parameters, enabling type-changing fluent operations.
Interface methods cannot declare type parameters, so an interface-based query
would constrain that design without providing a current requirement. Generic
methods allow `Select` and `SelectMany` to return queries with different element
types while preserving fluent chaining. Additional operators remain planned.

Storing the slice directly would be simpler for slice-only queries and could
avoid iterator-function overhead. The `iter.Seq` representation instead
supports lazy composition without limiting queries to slices, but may
introduce indirection and allocations. Repeatability depends on the sequence
source; the initial slice-backed queries are repeatable.

An eager snapshot at `From` would isolate results from later replacements of
source elements and pay for traversal and allocation once, even if the query
were never consumed; referenced data could still be shared. The chosen lazy
binding avoids that upfront copy but observes changes to the borrowed slice
and re-enumerates on each `ToSlice` call. Materialization is explicitly eager
and allocates result storage for non-empty queries.

The standard-library iterator and slice APIs provide the implementation
building blocks without adding external runtime dependencies. `From`,
`ToSlice`, and the optional retrieval methods `First`, `Last`, and `ElementAt`
do not require errors because their `(T, bool)` results represent absence.
`Single` uses sentinel errors because its empty and multiple-element outcomes
are distinct cardinality failures.

These language capabilities are described in the
[Go 1.27 release documentation](https://go.dev/doc/go1.27) and the
[Go blog's generic methods overview](https://go.dev/blog/generic-methods).

## Package Organization

The project remains a single Go module. The root `gophinq` package contains
core LINQ-inspired query and collection operations. Future domain packages
include `numeric/` for numeric utilities and `stringx/` for string utilities;
the latter avoids confusion with the standard-library `strings` package.
Practical examples belong under `examples/`, organized by domain.

`internal/iterator/` and `internal/constraints/` are reserved for shared
private helpers only when actual functionality requires them. Future packages
and directories are architectural plans, not part of the initial core query
implementation.

Keep source files organized by functional responsibility and tests alongside
the corresponding source. Benchmarks belong in the relevant test files.

Keep package boundaries clear and dependency directions acyclic. The root
package must not depend on future domain packages. Public packages may share
helpers from `internal/` when needed, but internal packages must not depend on
public packages. Examples depend on public APIs, not on implementation details.
Avoid introducing abstractions or helper packages before there is a concrete
need.

## Development Tooling

The YSH task runner in `run.ysh` uses the reusable framework in
`scripts/lib/task-file.ysh`, separate from the library API. A caller sources it,
defines tasks, and calls `task-file "$0" @ARGV`. Public tasks use `proc name {` headers
and a contiguous `## summary:` comment; optional `## usage:`,
`## description:`, and `## options:` comments support inline text and `##`
continuation lines. Procedures without a summary and names beginning with `_`
are not exposed. `help`, `list-tasks`, `task-file`, and `builtin` are reserved.

Discovery parses the debug syntax-tree output of YSH 0.37.0 and requires that
version. Unsupported tree layouts and public procedure signatures fail rather
than being guessed. The caller must resolve the library and task-source paths;
task bodies remain responsible for their own working-directory requirements.

An optional Nix flake pins a development shell with Go, YSH, Git, scanners,
Delve, AWK, and a C compiler. `scripts/shell.sh` launches it; native Go
development remains available without Nix. Nix tool overrides match the
versions pinned in `go.mod` and are built with Go 1.27.

Go tool directives pin development tools without adding runtime imports to
the library. Optional POSIX shell hooks in `.hooks/` use a staged index
snapshot and delegate validation to `run.ysh`. Hook installation is
repository-local and refuses existing custom configurations.

## Repository Structure

- `go.mod` defines the module path and minimum Go version.
- `README.md` introduces the project and current status.
- `docs/` contains permanent project guidance and planning documentation.
- `.github/copilot-instructions.md` defines the development workflow.
- `assets/` contains project branding.

The initial root-package source files are introduced by the core query
architecture work. Future domain and internal packages are created only when
they contain necessary functionality.
