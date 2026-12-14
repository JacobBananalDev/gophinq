package gophinq_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func ExampleQuery_First() {
	value, ok := gophinq.From([]int{0, 2, 3}).First()
	fmt.Println(value, ok)
	// Output: 0 true
}

func ExampleQuery_Last() {
	value, ok := gophinq.From([]int{1, 2, 3}).Last()
	fmt.Println(value, ok)
	// Output: 3 true
}

func TestFirst(t *testing.T) {
	tests := []struct {
		name   string
		query  gophinq.Query[int]
		want   int
		wantOK bool
	}{
		{
			name:   "first value",
			query:  gophinq.From([]int{2, 3, 4}),
			want:   2,
			wantOK: true,
		},
		{
			name:   "zero-valued first element",
			query:  gophinq.From([]int{0, 2, 3}),
			want:   0,
			wantOK: true,
		},
		{
			name:  "nil source",
			query: gophinq.From([]int(nil)),
		},
		{
			name:  "empty source",
			query: gophinq.From([]int{}),
		},
		{
			name:  "zero-value query",
			query: gophinq.Query[int]{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.query.First()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("First() = (%d, %t), want (%d, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestLast(t *testing.T) {
	tests := []struct {
		name   string
		query  gophinq.Query[int]
		want   int
		wantOK bool
	}{
		{
			name:   "last value",
			query:  gophinq.From([]int{2, 3, 4}),
			want:   4,
			wantOK: true,
		},
		{
			name:   "zero-valued last element",
			query:  gophinq.From([]int{2, 3, 0}),
			want:   0,
			wantOK: true,
		},
		{
			name:  "nil source",
			query: gophinq.From([]int(nil)),
		},
		{
			name:  "empty source",
			query: gophinq.From([]int{}),
		},
		{
			name:  "zero-value query",
			query: gophinq.Query[int]{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.query.Last()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Last() = (%d, %t), want (%d, %t)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestLastWithCustomType(t *testing.T) {
	type record struct {
		name string
	}

	want := record{name: "Grace"}
	got, ok := gophinq.From([]record{{name: "Ada"}, want}).Last()
	if !ok || got != want {
		t.Errorf("Last() = (%v, %t), want (%v, true)", got, ok, want)
	}
}

func TestFirstWithCustomType(t *testing.T) {
	type record struct {
		name string
	}

	want := record{name: "Ada"}
	got, ok := gophinq.From([]record{want, {name: "Grace"}}).First()
	if !ok || got != want {
		t.Errorf("First() = (%v, %t), want (%v, true)", got, ok, want)
	}
}

func TestFirstStopsAfterFirstYield(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, ok := query.First()
	if got != 1 || !ok {
		t.Fatalf("First() = (%d, %t), want (1, true)", got, ok)
	}
	if predicateCalls != 1 {
		t.Errorf("predicate called %d times, want 1", predicateCalls)
	}
}

func TestLastConsumesEntireSequence(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, ok := query.Last()
	if got != 3 || !ok {
		t.Fatalf("Last() = (%d, %t), want (3, true)", got, ok)
	}
	if predicateCalls != 3 {
		t.Errorf("predicate called %d times, want 3", predicateCalls)
	}
}

func TestFirstComposesWithWhereSelectAndSelectMany(t *testing.T) {
	query := gophinq.From([][]int{{1, 2}, {3, 4}}).
		SelectMany(func(values []int) []int { return values }).
		Where(func(value int) bool { return value%2 == 0 }).
		Select(strconv.Itoa)

	got, ok := query.First()
	if got != "2" || !ok {
		t.Errorf("First() = (%q, %t), want (%q, true)", got, ok, "2")
	}
}

func TestLastComposesWithWhereSelectAndSelectMany(t *testing.T) {
	query := gophinq.From([][]int{{1, 2}, {3, 4}}).
		SelectMany(func(values []int) []int { return values }).
		Where(func(value int) bool { return value%2 == 0 }).
		Select(strconv.Itoa)

	got, ok := query.Last()
	if got != "4" || !ok {
		t.Errorf("Last() = (%q, %t), want (%q, true)", got, ok, "4")
	}
}

func TestFirstCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{1, 2, 3}
	predicateCalls := 0
	query := gophinq.From(source).Where(func(int) bool {
		predicateCalls++
		return true
	})

	for range 2 {
		if got, ok := query.First(); got != 1 || !ok {
			t.Fatalf("First() = (%d, %t), want (1, true)", got, ok)
		}
	}
	if predicateCalls != 2 {
		t.Errorf("predicate called %d times across two enumerations, want 2", predicateCalls)
	}
	if source[0] != 1 || source[1] != 2 || source[2] != 3 {
		t.Errorf("source after First() = %v, want [1 2 3]", source)
	}
}

func TestLastCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{1, 2, 3}
	predicateCalls := 0
	query := gophinq.From(source).Where(func(int) bool {
		predicateCalls++
		return true
	})

	for range 2 {
		if got, ok := query.Last(); got != 3 || !ok {
			t.Fatalf("Last() = (%d, %t), want (3, true)", got, ok)
		}
	}
	if predicateCalls != 6 {
		t.Errorf("predicate called %d times across two enumerations, want 6", predicateCalls)
	}
	if source[0] != 1 || source[1] != 2 || source[2] != 3 {
		t.Errorf("source after Last() = %v, want [1 2 3]", source)
	}
}

var (
	firstBenchmarkValue int
	firstBenchmarkOK    bool
	lastBenchmarkValue  int
	lastBenchmarkOK     bool
)

func BenchmarkFirst(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		firstBenchmarkValue, firstBenchmarkOK = query.First()
	}
}

func BenchmarkLast(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		lastBenchmarkValue, lastBenchmarkOK = query.Last()
	}
}
