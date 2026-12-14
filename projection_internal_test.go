package gophinq

import (
	"slices"
	"testing"
)

func TestSelectStopsWhenYieldReturnsFalse(t *testing.T) {
	sourceCalls := 0
	source := Query[int]{
		seq: func(yield func(int) bool) {
			for _, value := range []int{1, 2, 3, 4} {
				sourceCalls++
				if !yield(value) {
					return
				}
			}
		},
	}

	selectorCalls := 0
	query := source.Select(func(value int) int {
		selectorCalls++
		return value * 10
	})

	var got []int
	query.seq(func(value int) bool {
		got = append(got, value)
		return len(got) < 2
	})

	if want := []int{10, 20}; !slices.Equal(got, want) {
		t.Errorf("yielded values = %v, want %v", got, want)
	}
	if selectorCalls != 2 {
		t.Errorf("selector called %d times, want 2", selectorCalls)
	}
	if sourceCalls != 2 {
		t.Errorf("source yielded %d times, want 2", sourceCalls)
	}
}
