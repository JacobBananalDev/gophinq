package gophinq_test

import (
	"slices"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func TestWhere(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  []int
	}{
		{
			name:  "matching values preserve source order",
			query: gophinq.From([]int{5, 2, 4, 1, 6}).Where(func(value int) bool { return value%2 == 0 }),
			want:  []int{2, 4, 6},
		},
		{
			name:  "all match",
			query: gophinq.From([]int{2, 4, 6}).Where(func(value int) bool { return value%2 == 0 }),
			want:  []int{2, 4, 6},
		},
		{
			name:  "no match",
			query: gophinq.From([]int{1, 3, 5}).Where(func(value int) bool { return value%2 == 0 }),
		},
		{
			name:  "nil source",
			query: gophinq.From([]int(nil)).Where(func(int) bool { return true }),
		},
		{
			name:  "empty source",
			query: gophinq.From([]int{}).Where(func(int) bool { return true }),
		},
		{
			name:  "zero-value query",
			query: (gophinq.Query[int]{}).Where(func(int) bool { return true }),
		},
		{
			name: "chained filters",
			query: gophinq.From([]int{1, 2, 3, 4, 5, 6}).
				Where(func(value int) bool { return value%2 == 0 }).
				Where(func(value int) bool { return value > 2 }),
			want: []int{4, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.query.ToSlice()
			if !slices.Equal(got, tt.want) {
				t.Errorf("Where().ToSlice() = %v, want %v", got, tt.want)
			}
			if tt.want == nil && got != nil {
				t.Errorf("Where().ToSlice() = %#v, want nil", got)
			}
		})
	}
}

func TestWhereWithCustomType(t *testing.T) {
	type person struct {
		name string
		age  int
	}

	query := gophinq.From([]person{
		{name: "Ada", age: 36},
		{name: "Linus", age: 18},
		{name: "Grace", age: 45},
	}).Where(func(value person) bool { return value.age >= 30 })

	want := []person{
		{name: "Ada", age: 36},
		{name: "Grace", age: 45},
	}
	if got := query.ToSlice(); !slices.Equal(got, want) {
		t.Errorf("Where().ToSlice() = %v, want %v", got, want)
	}
}

func TestWhereIsLazyAndReevaluatesTheSource(t *testing.T) {
	source := []int{1, 2, 3}
	predicateCalls := 0
	query := gophinq.From(source).Where(func(value int) bool {
		predicateCalls++
		return value%2 == 0
	})

	if predicateCalls != 0 {
		t.Fatalf("predicate called during query construction %d times, want 0", predicateCalls)
	}

	if got, want := query.ToSlice(), []int{2}; !slices.Equal(got, want) {
		t.Fatalf("first ToSlice() = %v, want %v", got, want)
	}
	if predicateCalls != len(source) {
		t.Fatalf("predicate called %d times after first enumeration, want %d", predicateCalls, len(source))
	}

	source[0] = 4
	if got, want := query.ToSlice(), []int{4, 2}; !slices.Equal(got, want) {
		t.Fatalf("second ToSlice() = %v, want %v", got, want)
	}
	if predicateCalls != 2*len(source) {
		t.Fatalf("predicate called %d times after second enumeration, want %d", predicateCalls, 2*len(source))
	}
	if want := []int{4, 2, 3}; !slices.Equal(source, want) {
		t.Errorf("source after filtering = %v, want unchanged %v", source, want)
	}
}

func TestWherePanicsImmediatelyOnNilPredicate(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Error("Where(nil) did not panic")
		}
	}()

	_ = gophinq.From([]int{1}).Where(nil)
}

var whereSliceSink []int

func BenchmarkWhere(b *testing.B) {
	source := make([]int, 1024)
	for i := range source {
		source[i] = i
	}

	query := gophinq.From(source).Where(func(value int) bool { return value%2 == 0 })
	b.ReportAllocs()

	for b.Loop() {
		whereSliceSink = query.ToSlice()
	}
}
