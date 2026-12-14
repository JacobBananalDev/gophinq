package gophinq_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func ExampleQuery_Any() {
	query := gophinq.From([]int{1, 2, 3})
	fmt.Println(query.Any())
	fmt.Println(query.Where(func(value int) bool { return value > 3 }).Any())
	// Output:
	// true
	// false
}

func TestAny(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  bool
	}{
		{name: "nil source", query: gophinq.From([]int(nil))},
		{name: "empty source", query: gophinq.From([]int{})},
		{name: "zero-value query", query: gophinq.Query[int]{}},
		{name: "zero-valued element", query: gophinq.From([]int{0}), want: true},
		{name: "multiple elements", query: gophinq.From([]int{1, 2, 3}), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.query.Any(); got != tt.want {
				t.Errorf("Any() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestAnyWithCustomNonComparableType(t *testing.T) {
	type record struct {
		values []int
	}

	if !gophinq.From([]record{{values: []int{1}}}).Any() {
		t.Error("Any() = false, want true")
	}
}

func TestAnyComposesAndStopsEarly(t *testing.T) {
	tests := []struct {
		name      string
		match     string
		want      bool
		wantCalls int
	}{
		{name: "match", match: "2", want: true, wantCalls: 2},
		{name: "no match", match: "5", wantCalls: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			query := gophinq.From([][]int{{1, 2}, {3, 4}}).
				SelectMany(func(values []int) []int { return values }).
				Select(strconv.Itoa).
				Where(func(value string) bool {
					calls++
					return value == tt.match
				})

			if got := query.Any(); got != tt.want {
				t.Errorf("Any() = %t, want %t", got, tt.want)
			}
			if calls != tt.wantCalls {
				t.Errorf("predicate called %d times, want %d", calls, tt.wantCalls)
			}
		})
	}
}

func TestAnyCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{1, 2, 3}
	original := slices.Clone(source)
	calls := 0
	query := gophinq.From(source).Where(func(int) bool {
		calls++
		return true
	})

	for range 2 {
		if !query.Any() {
			t.Fatal("Any() = false, want true")
		}
	}
	if calls != 2 {
		t.Errorf("predicate called %d times, want 2", calls)
	}
	if !slices.Equal(source, original) {
		t.Errorf("source after Any() = %v, want %v", source, original)
	}
}

var anyBenchmarkResult bool

func BenchmarkAny(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		anyBenchmarkResult = query.Any()
	}
}
