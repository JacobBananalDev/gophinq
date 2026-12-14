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
