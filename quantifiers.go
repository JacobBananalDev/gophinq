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

// All reports whether predicate returns true for every element yielded by q.
// It returns true for an empty or zero-value query and stops enumeration at the
// first element for which predicate returns false. A nil predicate causes All
// to panic immediately.
func (q Query[T]) All(predicate func(T) bool) bool {
	if predicate == nil {
		panic("gophinq: All called with nil predicate")
	}

	if q.seq == nil {
		return true
	}

	all := true
	q.seq(func(value T) bool {
		if !predicate(value) {
			all = false
			return false
		}
		return true
	})
	return all
}

// Contains reports whether q yields an element for which equal(element, value)
// returns true. It stops enumeration at the first match and returns false for
// an empty or zero-value query. A nil equal function causes Contains to panic
// immediately.
func (q Query[T]) Contains(value T, equal func(T, T) bool) bool {
	if equal == nil {
		panic("gophinq: Contains called with nil equality function")
	}

	if q.seq == nil {
		return false
	}

	found := false
	q.seq(func(element T) bool {
		if equal(element, value) {
			found = true
			return false
		}
		return true
	})
	return found
}
