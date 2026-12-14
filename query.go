package gophinq

import (
	"iter"
	"slices"
)

// Query represents a lazy sequence of values of type T.
type Query[T any] struct {
	seq iter.Seq[T]
}

// From constructs a query that yields the elements of source in slice order.
// It does not copy source, so changes to its elements may be observed when the
// query is consumed. The sequence can be consumed repeatedly.
//
// Nil and empty slices produce queries that yield no values.
func From[T any](source []T) Query[T] {
	return Query[T]{seq: slices.Values(source)}
}
