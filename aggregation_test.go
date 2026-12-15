package gophinq_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func ExampleQuery_Count() {
	query := gophinq.From([]int{1, 2, 3})
	fmt.Println(query.Count())
	fmt.Println(gophinq.From([]string(nil)).Count())
	// Output:
	// 3
	// 0
}

func TestCount(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  int
	}{
		{name: "nil source", query: gophinq.From([]int(nil))},
		{name: "empty source", query: gophinq.From([]int{})},
		{name: "zero-value query"},
		{name: "one element", query: gophinq.From([]int{0}), want: 1},
		{name: "multiple elements", query: gophinq.From([]int{1, 2, 3}), want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.query.Count(); got != tt.want {
				t.Errorf("Count() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{1, 2, 3}
	original := slices.Clone(source)
	calls := 0
	query := gophinq.From(source).Where(func(int) bool {
		calls++
		return true
	})

	for range 2 {
		if got := query.Count(); got != len(source) {
			t.Fatalf("Count() = %d, want %d", got, len(source))
		}
	}
	if calls != 2*len(source) {
		t.Errorf("predicate called %d times, want %d", calls, 2*len(source))
	}
	if !slices.Equal(source, original) {
		t.Errorf("source after Count() = %v, want unchanged %v", source, original)
	}
}

var countBenchmarkResult int

func BenchmarkCount(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		countBenchmarkResult = query.Count()
	}
}
