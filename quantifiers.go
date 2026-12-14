package gophinq

// Any reports whether q yields at least one element. It stops enumeration after
// the first element and returns false for an empty or zero-value query.
// To test a predicate, compose Any with Where.
func (q Query[T]) Any() bool {
	if q.seq == nil {
		return false
	}

	found := false
	q.seq(func(T) bool {
		found = true
		return false
	})
	return found
}
