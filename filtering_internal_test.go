package gophinq

import (
	"slices"
	"testing"
)

func TestWhereStopsWhenYieldReturnsFalse(t *testing.T) {
	predicateCalls := 0
	query := From([]int{1, 2, 3, 4}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	var got []int
	query.seq(func(value int) bool {
		got = append(got, value)
		return value < 2
	})

	if want := []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("yielded values = %v, want %v", got, want)
	}
	if predicateCalls != 2 {
		t.Errorf("predicate called %d times, want 2", predicateCalls)
	}
}
