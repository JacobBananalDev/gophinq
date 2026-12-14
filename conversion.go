package gophinq

import "slices"

// ToSlice eagerly materializes the query's elements into a slice, preserving
// their iteration order. It returns nil when the query yields no elements.
func (q Query[T]) ToSlice() []T {
	if q.seq == nil {
		return nil
	}

	return slices.Collect(q.seq)
}
