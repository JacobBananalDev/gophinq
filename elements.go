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

// Single returns the only element yielded by q and nil, or the zero value and
// ErrNoElements if q yields no elements. It returns ErrMultipleElements and
// the zero value if q yields more than one element.
func (q Query[T]) Single() (T, error) {
	var zero T
	if q.seq == nil {
		return zero, ErrNoElements
	}

	var result T
	found := false
	var err error
	q.seq(func(value T) bool {
		if found {
			err = ErrMultipleElements
			return false
		}
		result = value
		found = true
		return true
	})
	if err != nil {
		return zero, err
	}
	if !found {
		return zero, ErrNoElements
	}
	return result, nil
}

// ElementAt returns the element at the zero-based index and true, or the zero
// value and false if the index is negative or outside q. It stops enumeration
// once the element is found.
func (q Query[T]) ElementAt(index int) (T, bool) {
	var zero T
	if index < 0 || q.seq == nil {
		return zero, false
	}

	var result T
	position := 0
	found := false
	q.seq(func(value T) bool {
		if position == index {
			result = value
			found = true
			return false
		}
		position++
		return true
	})
	if !found {
		return zero, false
	}
	return result, true
}
