package gophinq

// First returns the first element yielded by q and true, or the zero value and
// false if q yields no elements. It stops enumeration after the first element.
func (q Query[T]) First() (T, bool) {
	var zero T
	if q.seq == nil {
		return zero, false
	}
	var result T
	found := false
	q.seq(func(value T) bool {
		result = value
		found = true
		return false
	})
	if !found {
		return zero, false
	}
	return result, true
}

// Last returns the last element yielded by q and true, or the zero value and
// false if q yields no elements. It consumes the entire sequence.
func (q Query[T]) Last() (T, bool) {
	var zero T
	if q.seq == nil {
		return zero, false
	}

	var result T
	found := false
	q.seq(func(value T) bool {
		result = value
		found = true
		return true
	})
	if !found {
		return zero, false
	}
	return result, true
}
