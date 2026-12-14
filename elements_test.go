package gophinq_test

import (
	"errors"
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

func ExampleQuery_Single() {
	value, err := gophinq.From([]int{42}).Single()
	fmt.Println(value, err)
	// Output: 42 <nil>
}

func ExampleQuery_ElementAt() {
	value, ok := gophinq.From([]string{"Ada", "Grace"}).ElementAt(1)
	fmt.Println(value, ok)
	// Output: Grace true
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

func TestSingle(t *testing.T) {
	tests := []struct {
		name    string
		query   gophinq.Query[int]
		want    int
		wantErr error
	}{
		{
			name:  "single value",
			query: gophinq.From([]int{42}),
			want:  42,
		},
		{
			name:  "zero-valued single element",
			query: gophinq.From([]int{0}),
		},
		{
			name:    "nil source",
			query:   gophinq.From([]int(nil)),
			wantErr: gophinq.ErrNoElements,
		},
		{
			name:    "empty source",
			query:   gophinq.From([]int{}),
			wantErr: gophinq.ErrNoElements,
		},
		{
			name:    "zero-value query",
			query:   gophinq.Query[int]{},
			wantErr: gophinq.ErrNoElements,
		},
		{
			name:    "multiple elements",
			query:   gophinq.From([]int{1, 2, 3}),
			wantErr: gophinq.ErrMultipleElements,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.query.Single()
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("Single() = (%d, %v), want (%d, %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSingleWithCustomType(t *testing.T) {
	type record struct {
		name string
	}

	want := record{name: "Ada"}
	got, err := gophinq.From([]record{want}).Single()
	if err != nil || got != want {
		t.Errorf("Single() = (%v, %v), want (%v, nil)", got, err, want)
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

func TestElementAt(t *testing.T) {
	tests := []struct {
		name   string
		query  gophinq.Query[int]
		index  int
		want   int
		wantOK bool
	}{
		{
			name:   "first element",
			query:  gophinq.From([]int{2, 3, 4}),
			index:  0,
			want:   2,
			wantOK: true,
		},
		{
			name:   "middle element",
			query:  gophinq.From([]int{2, 3, 4}),
			index:  1,
			want:   3,
			wantOK: true,
		},
		{
			name:   "last element",
			query:  gophinq.From([]int{2, 3, 4}),
			index:  2,
			want:   4,
			wantOK: true,
		},
		{
			name:   "zero-valued element",
			query:  gophinq.From([]int{1, 0, 3}),
			index:  1,
			want:   0,
			wantOK: true,
		},
		{
			name:  "negative index",
			query: gophinq.From([]int{1, 2, 3}),
			index: -1,
		},
		{
			name:  "out-of-range index",
			query: gophinq.From([]int{1, 2, 3}),
			index: 3,
		},
		{
			name:  "nil source",
			query: gophinq.From([]int(nil)),
			index: 0,
		},
		{
			name:  "empty source",
			query: gophinq.From([]int{}),
			index: 0,
		},
		{
			name:  "zero-value query",
			query: gophinq.Query[int]{},
			index: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.query.ElementAt(tt.index)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ElementAt(%d) = (%d, %t), want (%d, %t)", tt.index, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestElementAtWithCustomType(t *testing.T) {
	type record struct {
		name string
	}

	want := record{name: "Grace"}
	got, ok := gophinq.From([]record{{name: "Ada"}, want}).ElementAt(1)
	if !ok || got != want {
		t.Errorf("ElementAt(1) = (%v, %t), want (%v, true)", got, ok, want)
	}
}

func TestSingleStopsAfterSecondYield(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, err := query.Single()
	if got != 0 || !errors.Is(err, gophinq.ErrMultipleElements) {
		t.Fatalf("Single() = (%d, %v), want (0, %v)", got, err, gophinq.ErrMultipleElements)
	}
	if predicateCalls != 2 {
		t.Errorf("predicate called %d times, want 2", predicateCalls)
	}
}

func TestElementAtStopsAfterRequestedIndex(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, ok := query.ElementAt(1)
	if got != 2 || !ok {
		t.Fatalf("ElementAt(1) = (%d, %t), want (2, true)", got, ok)
	}
	if predicateCalls != 2 {
		t.Errorf("predicate called %d times, want 2", predicateCalls)
	}
}

func TestElementAtNegativeIndexDoesNotEnumerate(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, ok := query.ElementAt(-1)
	if got != 0 || ok {
		t.Fatalf("ElementAt(-1) = (%d, %t), want (0, false)", got, ok)
	}
	if predicateCalls != 0 {
		t.Errorf("predicate called %d times, want 0", predicateCalls)
	}
}

func TestElementAtOutOfRangeConsumesSequence(t *testing.T) {
	predicateCalls := 0
	query := gophinq.From([]int{1, 2, 3}).Where(func(int) bool {
		predicateCalls++
		return true
	})

	got, ok := query.ElementAt(3)
	if got != 0 || ok {
		t.Fatalf("ElementAt(3) = (%d, %t), want (0, false)", got, ok)
	}
	if predicateCalls != 3 {
		t.Errorf("predicate called %d times, want 3", predicateCalls)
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

func TestSingleComposesWithWhereSelectAndSelectMany(t *testing.T) {
	query := gophinq.From([][]int{{1, 2}, {3}}).
		SelectMany(func(values []int) []int { return values }).
		Where(func(value int) bool { return value == 2 }).
		Select(strconv.Itoa)

	got, err := query.Single()
	if got != "2" || err != nil {
		t.Errorf("Single() = (%q, %v), want (%q, nil)", got, err, "2")
	}
}

func TestElementAtComposesWithWhereSelectAndSelectMany(t *testing.T) {
	query := gophinq.From([][]int{{1, 2}, {3, 4}}).
		SelectMany(func(values []int) []int { return values }).
		Where(func(value int) bool { return value%2 == 0 }).
		Select(strconv.Itoa)

	got, ok := query.ElementAt(1)
	if got != "4" || !ok {
		t.Errorf("ElementAt(1) = (%q, %t), want (%q, true)", got, ok, "4")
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

func TestSingleCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{42}
	predicateCalls := 0
	query := gophinq.From(source).Where(func(int) bool {
		predicateCalls++
		return true
	})

	for range 2 {
		if got, err := query.Single(); got != 42 || err != nil {
			t.Fatalf("Single() = (%d, %v), want (42, nil)", got, err)
		}
	}
	if predicateCalls != 2 {
		t.Errorf("predicate called %d times across two enumerations, want 2", predicateCalls)
	}
	if source[0] != 42 {
		t.Errorf("source after Single() = %v, want [42]", source)
	}
}

func TestElementAtCanBeRepeatedWithoutMutatingSource(t *testing.T) {
	source := []int{1, 2, 3}
	predicateCalls := 0
	query := gophinq.From(source).Where(func(int) bool {
		predicateCalls++
		return true
	})

	for range 2 {
		if got, ok := query.ElementAt(1); got != 2 || !ok {
			t.Fatalf("ElementAt(1) = (%d, %t), want (2, true)", got, ok)
		}
	}
	if predicateCalls != 4 {
		t.Errorf("predicate called %d times across two enumerations, want 4", predicateCalls)
	}
	if source[0] != 1 || source[1] != 2 || source[2] != 3 {
		t.Errorf("source after ElementAt() = %v, want [1 2 3]", source)
	}
}

var (
	firstBenchmarkValue     int
	firstBenchmarkOK        bool
	lastBenchmarkValue      int
	lastBenchmarkOK         bool
	singleBenchmarkValue    int
	singleBenchmarkError    error
	elementAtBenchmarkValue int
	elementAtBenchmarkOK    bool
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

func BenchmarkSingle(b *testing.B) {
	query := gophinq.From([]int{42})
	b.ReportAllocs()

	for b.Loop() {
		singleBenchmarkValue, singleBenchmarkError = query.Single()
	}
}

func BenchmarkElementAt(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		elementAtBenchmarkValue, elementAtBenchmarkOK = query.ElementAt(512)
	}
}
