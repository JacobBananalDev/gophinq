package gophinq_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func ExampleQuery_Select() {
	query := gophinq.From([]int{1, 2, 3}).
		Select(func(value int) string { return strconv.Itoa(value) })
	fmt.Println(query.ToSlice())
	// Output: [1 2 3]
}

func TestSelect(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  []int
	}{
		{
			name:  "same-type projection preserves order",
			query: gophinq.From([]int{3, 1, 2}).Select(func(value int) int { return value * 2 }),
			want:  []int{6, 2, 4},
		},
		{
			name:  "nil source",
			query: gophinq.From([]int(nil)).Select(func(value int) int { return value }),
		},
		{
			name:  "empty source",
			query: gophinq.From([]int{}).Select(func(value int) int { return value }),
		},
		{
			name:  "zero-value query",
			query: (gophinq.Query[int]{}).Select(func(value int) int { return value }),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.query.ToSlice()
			if !slices.Equal(got, tt.want) {
				t.Errorf("Select().ToSlice() = %v, want %v", got, tt.want)
			}
			if tt.want == nil && got != nil {
				t.Errorf("Select().ToSlice() = %#v, want nil", got)
			}
		})
	}
}

func TestSelectChainingWithWhere(t *testing.T) {
	type person struct {
		name string
		age  int
	}

	source := []person{
		{name: "Ada", age: 36},
		{name: "Linus", age: 18},
		{name: "Grace", age: 45},
	}
	original := slices.Clone(source)

	query := gophinq.From(source).
		Where(func(value person) bool { return value.age >= 30 }).
		Select(func(value person) int { return value.age }).
		Select[string](strconv.Itoa).
		Where(func(value string) bool { return value != "36" })

	if got, want := query.ToSlice(), []string{"45"}; !slices.Equal(got, want) {
		t.Errorf("chained Select().ToSlice() = %v, want %v", got, want)
	}
	if !slices.Equal(source, original) {
		t.Errorf("source after projection = %v, want unchanged %v", source, original)
	}
}

func TestSelectIsLazyAndReevaluatesTheSource(t *testing.T) {
	source := []int{1, 2, 3}
	selectorCalls := 0
	query := gophinq.From(source).Select(func(value int) int {
		selectorCalls++
		return value * 2
	})

	if selectorCalls != 0 {
		t.Fatalf("selector called during query construction %d times, want 0", selectorCalls)
	}

	if got, want := query.ToSlice(), []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Fatalf("first ToSlice() = %v, want %v", got, want)
	}
	if selectorCalls != len(source) {
		t.Fatalf("selector called %d times after first enumeration, want %d", selectorCalls, len(source))
	}

	source[0] = 4
	if got, want := query.ToSlice(), []int{8, 4, 6}; !slices.Equal(got, want) {
		t.Fatalf("second ToSlice() = %v, want %v", got, want)
	}
	if selectorCalls != 2*len(source) {
		t.Errorf("selector called %d times after second enumeration, want %d", selectorCalls, 2*len(source))
	}
	if want := []int{4, 2, 3}; !slices.Equal(source, want) {
		t.Errorf("source after projection = %v, want unchanged %v", source, want)
	}
}

func TestSelectPanicsImmediatelyOnNilSelector(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
	}{
		{name: "non-empty query", query: gophinq.From([]int{1})},
		{name: "empty query", query: gophinq.From([]int{})},
		{name: "zero-value query"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered == nil {
					t.Error("Select(nil) did not panic immediately")
				}
			}()

			_ = tt.query.Select[string](nil)
		})
	}
}

var selectSliceSink []int

func BenchmarkSelect(b *testing.B) {
	source := make([]int, 1024)
	for i := range source {
		source[i] = i
	}

	query := gophinq.From(source).Select(func(value int) int { return value * 2 })
	b.ReportAllocs()

	for b.Loop() {
		selectSliceSink = query.ToSlice()
	}
}
