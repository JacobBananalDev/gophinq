package gophinq

import "cmp"

// Number is the set of integer and floating-point types supported by numeric
// aggregation operations, including user-defined types with those underlying
// types.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Count returns the number of elements yielded by q. It consumes the entire
// sequence in O(n) time and O(1) auxiliary space without materializing it. It
// returns zero for an empty or zero-value query.
func (q Query[T]) Count() int {
	if q.seq == nil {
		return 0
	}

	count := 0
	q.seq(func(T) bool {
		count++
		return true
	})
	return count
}

// Sum returns the sum of the values yielded by q. It returns the zero value
// for an empty or zero-value query. It consumes q once without materializing
// it and uses constant auxiliary space. The result preserves N; integer
// overflow and floating-point precision follow Go arithmetic for N.
func Sum[N Number](q Query[N]) N {
	var sum N
	if q.seq == nil {
		return sum
	}

	q.seq(func(value N) bool {
		sum += value
		return true
	})
	return sum
}

// SumBy returns the sum of selector applied to each value yielded by q. It
// returns the zero value for an empty or zero-value query. It consumes q once
// without materializing it and uses constant auxiliary space. The selector is
// evaluated once per yielded value during each enumeration. A nil selector
// causes SumBy to panic immediately.
func (q Query[T]) SumBy[N Number](selector func(T) N) N {
	if selector == nil {
		panic("gophinq: SumBy called with nil selector")
	}

	var sum N
	if q.seq == nil {
		return sum
	}

	q.seq(func(value T) bool {
		sum += selector(value)
		return true
	})
	return sum
}

// Average returns the average of the values yielded by q as a float64. It
// returns ErrNoElements and zero for an empty or zero-value query. Values are
// converted to float64 before accumulation. It consumes q once without
// materializing it and uses constant auxiliary space; results may round or
// overflow according to float64 arithmetic.
func Average[N Number](q Query[N]) (float64, error) {
	if q.seq == nil {
		return 0, ErrNoElements
	}

	var sum float64
	count := 0
	q.seq(func(value N) bool {
		sum += float64(value)
		count++
		return true
	})
	if count == 0 {
		return 0, ErrNoElements
	}
	return sum / float64(count), nil
}

// AverageBy returns the average of selector applied to each value yielded by q
// as a float64. It returns ErrNoElements and zero for an empty or zero-value
// query. Values are converted to float64 before accumulation. It consumes q
// once without materializing it and uses constant auxiliary space. The
// selector is evaluated once per yielded value during each enumeration. A nil
// selector causes AverageBy to panic immediately.
func (q Query[T]) AverageBy[N Number](selector func(T) N) (float64, error) {
	if selector == nil {
		panic("gophinq: AverageBy called with nil selector")
	}

	if q.seq == nil {
		return 0, ErrNoElements
	}

	var sum float64
	count := 0
	q.seq(func(value T) bool {
		sum += float64(selector(value))
		count++
		return true
	})
	if count == 0 {
		return 0, ErrNoElements
	}
	return sum / float64(count), nil
}

// Min returns the smallest value yielded by q and true, or the zero value and
// false if q yields no values. It consumes q once without materializing it and
// uses constant auxiliary space. Values are ordered using cmp.Compare, which
// treats NaN as less than non-NaN values and equal to other NaNs.
func Min[N cmp.Ordered](q Query[N]) (N, bool) {
	var minimum N
	found := false
	if q.seq == nil {
		return minimum, false
	}

	q.seq(func(value N) bool {
		if !found || cmp.Compare(value, minimum) < 0 {
			minimum = value
			found = true
		}
		return true
	})
	return minimum, found
}

// MinBy returns the first value with the smallest key yielded by selector. It
// returns the zero value and false if q yields no values. It consumes q once
// without materializing it and uses constant auxiliary space. The selector is
// evaluated once per yielded value. Keys are ordered using cmp.Compare, which
// treats NaN as less than non-NaN values and equal to other NaNs. A nil
// selector causes MinBy to panic immediately.
func (q Query[T]) MinBy[K cmp.Ordered](selector func(T) K) (T, bool) {
	if selector == nil {
		panic("gophinq: MinBy called with nil selector")
	}

	var minimum T
	var minimumKey K
	found := false
	if q.seq == nil {
		return minimum, false
	}

	q.seq(func(value T) bool {
		key := selector(value)
		if !found || cmp.Compare(key, minimumKey) < 0 {
			minimum = value
			minimumKey = key
			found = true
		}
		return true
	})
	return minimum, found
}

// Max returns the largest value yielded by q and true, or the zero value and
// false if q yields no values. It consumes q once without materializing it and
// uses constant auxiliary space. Values are ordered using cmp.Compare, which
// treats NaN as less than non-NaN values and equal to other NaNs.
func Max[N cmp.Ordered](q Query[N]) (N, bool) {
	var maximum N
	found := false
	if q.seq == nil {
		return maximum, false
	}

	q.seq(func(value N) bool {
		if !found || cmp.Compare(value, maximum) > 0 {
			maximum = value
			found = true
		}
		return true
	})
	return maximum, found
}

// MaxBy returns the first value with the largest key yielded by selector. It
// returns the zero value and false if q yields no values. It consumes q once
// without materializing it and uses constant auxiliary space. The selector is
// evaluated once per yielded value. Keys are ordered using cmp.Compare, which
// treats NaN as less than non-NaN values and equal to other NaNs. A nil
// selector causes MaxBy to panic immediately.
func (q Query[T]) MaxBy[K cmp.Ordered](selector func(T) K) (T, bool) {
	if selector == nil {
		panic("gophinq: MaxBy called with nil selector")
	}

	var maximum T
	var maximumKey K
	found := false
	if q.seq == nil {
		return maximum, false
	}

	q.seq(func(value T) bool {
		key := selector(value)
		if !found || cmp.Compare(key, maximumKey) > 0 {
			maximum = value
			maximumKey = key
			found = true
		}
		return true
	})
	return maximum, found
}

// Aggregate folds the values yielded by q into an accumulator starting with
// seed. It returns seed unchanged for an empty or zero-value query. The
// accumulator is evaluated once per yielded value during each enumeration;
// accumulator type U may differ from T. Aggregate consumes q once without
// materializing it and uses constant auxiliary space, excluding allocations
// performed by the accumulator. A nil accumulator causes an immediate panic.
func (q Query[T]) Aggregate[U any](seed U, accumulator func(U, T) U) U {
	if accumulator == nil {
		panic("gophinq: Aggregate called with nil accumulator")
	}

	result := seed
	if q.seq == nil {
		return result
	}

	q.seq(func(value T) bool {
		result = accumulator(result, value)
		return true
	})
	return result
}
