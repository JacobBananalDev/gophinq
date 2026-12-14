package gophinq

// Select returns a lazy query containing the result of applying selector to
// each element, preserving source order. The selector is evaluated during each
// enumeration. A nil selector causes Select to panic immediately. A zero-value
// query remains empty.
func (q Query[T]) Select[U any](selector func(T) U) Query[U] {
	if selector == nil {
		panic("gophinq: Select called with nil selector")
	}

	if q.seq == nil {
		return Query[U]{}
	}

	return Query[U]{
		seq: func(yield func(U) bool) {
			q.seq(func(value T) bool {
				return yield(selector(value))
			})
		},
	}
}

// SelectMany returns a lazy query that flattens the slices produced by selector,
// preserving source order and the order within each slice. The selector is
// evaluated during each enumeration; nil and empty result slices yield no
// values. A nil selector causes SelectMany to panic immediately. A zero-value
// query remains empty.
func (q Query[T]) SelectMany[U any](selector func(T) []U) Query[U] {
	if selector == nil {
		panic("gophinq: SelectMany called with nil selector")
	}

	if q.seq == nil {
		return Query[U]{}
	}

	return Query[U]{
		seq: func(yield func(U) bool) {
			q.seq(func(value T) bool {
				for _, result := range selector(value) {
					if !yield(result) {
						return false
					}
				}
				return true
			})
		},
	}
}
