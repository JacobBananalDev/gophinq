package gophinq

import "slices"

// ToSlice eagerly materializes the query's elements into a slice, preserving
// their iteration order. The result has independent slice storage, but elements
// are copied by value and may reference shared data. It returns nil when the
// query yields no elements, including for a zero-value Query.
func (q Query[T]) ToSlice() []T {
	if q.seq == nil {
		return nil
	}

	return slices.Collect(q.seq)
}
