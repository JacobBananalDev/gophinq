package gophinq

// Where returns a lazy query containing the elements for which predicate
// returns true, preserving their source order. The predicate is evaluated
// during each enumeration, and the source is not modified. A nil predicate
// causes Where to panic immediately. A zero-value query remains empty.
func (q Query[T]) Where(predicate func(T) bool) Query[T] {
	if predicate == nil {
		panic("gophinq: Where called with nil predicate")
	}

	if q.seq == nil {
		return Query[T]{}
	}

	return Query[T]{
		seq: func(yield func(T) bool) {
			q.seq(func(value T) bool {
				if !predicate(value) {
					return true
				}

				return yield(value)
			})
		},
	}
}
