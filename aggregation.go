package gophinq

// Count returns the number of elements yielded by q. It consumes the entire
// sequence without materializing it and returns zero for an empty or zero-value
// query.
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
