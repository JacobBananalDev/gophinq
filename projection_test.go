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

func ExampleQuery_SelectMany() {
	query := gophinq.From([][]string{{"one", "two"}, {"three"}}).
		SelectMany(func(values []string) []string { return values })
	fmt.Println(query.ToSlice())
	// Output: [one two three]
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

func TestSelectMany(t *testing.T) {
	identity := func(values []int) []int { return values }
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  []int
	}{
		{
			name:  "flatten in outer and inner order",
			query: gophinq.From([][]int{{3, 1}, nil, {}, {2, 4}}).SelectMany(identity),
			want:  []int{3, 1, 2, 4},
		},
		{
			name:  "nil source",
			query: gophinq.From([][]int(nil)).SelectMany(identity),
		},
		{
			name:  "empty source",
			query: gophinq.From([][]int{}).SelectMany(identity),
		},
		{
			name:  "empty inner slices",
			query: gophinq.From([][]int{nil, {}}).SelectMany(identity),
		},
		{
			name:  "zero-value query",
			query: (gophinq.Query[[]int]{}).SelectMany(identity),
		},
		{
			name:  "same-type projection",
			query: gophinq.From([]int{2, 1}).SelectMany(func(value int) []int { return []int{value, -value} }),
			want:  []int{2, -2, 1, -1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.query.ToSlice()
			if !slices.Equal(got, tt.want) {
				t.Errorf("SelectMany().ToSlice() = %v, want %v", got, tt.want)
			}
			if tt.want == nil && got != nil {
				t.Errorf("SelectMany().ToSlice() = %#v, want nil", got)
			}
		})
	}
}

func TestSelectManyChainingWithWhere(t *testing.T) {
	type group struct {
		active bool
		names  []string
	}
	source := []group{
		{active: true, names: []string{"Ada", "Grace"}},
		{active: false, names: []string{"Linus"}},
		{active: true, names: []string{"Ken", "Barbara"}},
	}

	query := gophinq.From(source).
		Where(func(value group) bool { return value.active }).
		SelectMany[string](func(value group) []string { return value.names }).
		Where(func(value string) bool { return len(value) > 3 })

	if got, want := query.ToSlice(), []string{"Grace", "Barbara"}; !slices.Equal(got, want) {
		t.Errorf("chained SelectMany().ToSlice() = %v, want %v", got, want)
	}
}

func TestSelectManyIsLazyAndReevaluatesTheSource(t *testing.T) {
	source := [][]int{{1, 2}, nil, {3}}
	selectorCalls := 0
	query := gophinq.From(source).SelectMany(func(values []int) []int {
		selectorCalls++
		return values
	})

	if selectorCalls != 0 {
		t.Fatalf("selector called during query construction %d times, want 0", selectorCalls)
	}
	if got, want := query.ToSlice(), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("first ToSlice() = %v, want %v", got, want)
	}
	if selectorCalls != len(source) {
		t.Fatalf("selector called %d times after first enumeration, want %d", selectorCalls, len(source))
	}
	if !slices.Equal(source[0], []int{1, 2}) || source[1] != nil || !slices.Equal(source[2], []int{3}) {
		t.Fatalf("source changed after first enumeration: %v", source)
	}

	source[0][0] = 4
	source[1] = []int{5}
	if got, want := query.ToSlice(), []int{4, 2, 5, 3}; !slices.Equal(got, want) {
		t.Fatalf("second ToSlice() = %v, want %v", got, want)
	}
	if selectorCalls != 2*len(source) {
		t.Errorf("selector called %d times after second enumeration, want %d", selectorCalls, 2*len(source))
	}
	if !slices.Equal(source[0], []int{4, 2}) || !slices.Equal(source[1], []int{5}) || !slices.Equal(source[2], []int{3}) {
		t.Errorf("source changed after second enumeration: %v", source)
	}
}

func TestSelectManyPanicsImmediatelyOnNilSelector(t *testing.T) {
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
					t.Error("SelectMany(nil) did not panic immediately")
				}
			}()

			_ = tt.query.SelectMany[string](nil)
		})
	}
}

var selectManySliceSink []int

func BenchmarkSelectMany(b *testing.B) {
	source := make([][]int, 512)
	for i := range source {
		source[i] = []int{i, i + 1}
	}

	query := gophinq.From(source).SelectMany(func(values []int) []int { return values })
	b.ReportAllocs()

	for b.Loop() {
		selectManySliceSink = query.ToSlice()
	}
}
