package gophinq_test

import (
	"fmt"
	"math"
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

func ExampleSum() {
	fmt.Println(gophinq.Sum(gophinq.From([]int{1, 2, 3, 4})))
	// Output: 10
}

func ExampleQuery_SumBy() {
	query := gophinq.From([]int{1, 2, 3})
	fmt.Println(query.SumBy(func(value int) int { return value * value }))
	// Output: 14
}

func ExampleAverage() {
	average, err := gophinq.Average(gophinq.From([]int{1, 2, 3, 4}))
	fmt.Println(average, err)
	// Output: 2.5 <nil>
}

func ExampleQuery_AverageBy() {
	average, err := gophinq.From([]int{1, 2, 3}).AverageBy(
		func(value int) float64 { return float64(value * value) },
	)
	fmt.Println(average, err)
	// Output: 4.666666666666667 <nil>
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

func TestSum(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  int
	}{
		{name: "nil source"},
		{name: "empty source", query: gophinq.From([]int{})},
		{name: "zero-value query"},
		{name: "one element", query: gophinq.From([]int{7}), want: 7},
		{name: "positive and negative", query: gophinq.From([]int{3, -2, 5}), want: 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gophinq.Sum(tt.query); got != tt.want {
				t.Errorf("Sum() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSumPreservesNamedNumericTypes(t *testing.T) {
	type namedInt int64
	type namedFloat float32

	var integerSum namedInt = gophinq.Sum(gophinq.From([]namedInt{2, 3, 5}))
	if integerSum != 10 {
		t.Errorf("Sum() = %d, want 10", integerSum)
	}

	var floatSum namedFloat = gophinq.Sum(gophinq.From([]namedFloat{1.25, 2.5}))
	if floatSum != 3.75 {
		t.Errorf("Sum() = %v, want 3.75", floatSum)
	}
}

func TestSumIntegerOverflowFollowsGoArithmetic(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if got, want := gophinq.Sum(gophinq.From([]int{maxInt, 1})), -maxInt-1; got != want {
		t.Errorf("Sum() with signed overflow = %d, want %d", got, want)
	}

	maxUint := ^uint(0)
	if got := gophinq.Sum(gophinq.From([]uint{maxUint, 1})); got != 0 {
		t.Errorf("Sum() with unsigned overflow = %d, want 0", got)
	}
}

func TestSumBy(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  int
	}{
		{name: "nil source"},
		{name: "empty source", query: gophinq.From([]int{})},
		{name: "zero-value query"},
		{name: "one element", query: gophinq.From([]int{4}), want: 8},
		{name: "multiple elements", query: gophinq.From([]int{1, 2, 3}), want: 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.query.SumBy(func(value int) int { return value * 2 })
			if got != tt.want {
				t.Errorf("SumBy() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSumByPreservesNamedNumericTypeAndCallsSelectorOncePerElement(t *testing.T) {
	type amount int64
	type item struct {
		value int
	}

	source := []item{{value: 1}, {value: 2}, {value: 3}}
	original := slices.Clone(source)
	calls := 0
	query := gophinq.From(source)
	selector := func(value item) amount {
		calls++
		return amount(value.value * 10)
	}

	for range 2 {
		var got amount = query.SumBy(selector)
		if got != 60 {
			t.Fatalf("SumBy() = %d, want 60", got)
		}
	}
	if calls != 2*len(source) {
		t.Errorf("selector called %d times, want %d", calls, 2*len(source))
	}
	if !slices.Equal(source, original) {
		t.Errorf("source after SumBy() = %v, want unchanged %v", source, original)
	}
}

func TestSumByPanicsImmediatelyOnNilSelector(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
	}{
		{name: "nonempty", query: gophinq.From([]int{1})},
		{name: "empty", query: gophinq.From([]int{})},
		{name: "zero-value query"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("SumBy(nil) did not panic")
				}
			}()
			tt.query.SumBy[int](nil)
		})
	}
}

func TestAverage(t *testing.T) {
	tests := []struct {
		name    string
		query   gophinq.Query[int]
		want    float64
		wantErr bool
	}{
		{name: "nil source", wantErr: true},
		{name: "empty source", query: gophinq.From([]int{}), wantErr: true},
		{name: "zero-value query", wantErr: true},
		{
			name:    "filtered empty query",
			query:   gophinq.From([]int{1}).Where(func(int) bool { return false }),
			wantErr: true,
		},
		{name: "one element", query: gophinq.From([]int{5}), want: 5},
		{name: "fractional average", query: gophinq.From([]int{1, 2}), want: 1.5},
		{name: "negative values", query: gophinq.From([]int{-2, 1}), want: -0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := gophinq.Average(tt.query)
			if tt.wantErr {
				if err != gophinq.ErrNoElements {
					t.Errorf("Average() error = %v, want %v", err, gophinq.ErrNoElements)
				}
				if got != 0 {
					t.Errorf("Average() = %v, want 0", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Average() error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("Average() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAverageFloat64PrecisionAndOverflow(t *testing.T) {
	largeInteger := int64(9_007_199_254_740_993)
	got, err := gophinq.Average(gophinq.From([]int64{largeInteger, largeInteger}))
	if err != nil {
		t.Fatalf("Average() error = %v, want nil", err)
	}
	if want := float64(largeInteger); got != want {
		t.Errorf("Average() for large integers = %.0f, want %.0f", got, want)
	}

	got, err = gophinq.Average(gophinq.From([]float64{math.MaxFloat64, math.MaxFloat64}))
	if err != nil {
		t.Fatalf("Average() error = %v, want nil", err)
	}
	if !math.IsInf(got, 1) {
		t.Errorf("Average() after float64 overflow = %v, want +Inf", got)
	}
}

func TestAverageBy(t *testing.T) {
	tests := []struct {
		name    string
		query   gophinq.Query[int]
		want    float64
		wantErr bool
	}{
		{name: "nil source", wantErr: true},
		{name: "empty source", query: gophinq.From([]int{}), wantErr: true},
		{name: "zero-value query", wantErr: true},
		{
			name:    "filtered empty query",
			query:   gophinq.From([]int{1}).Where(func(int) bool { return false }),
			wantErr: true,
		},
		{name: "one element", query: gophinq.From([]int{4}), want: 8},
		{name: "multiple elements", query: gophinq.From([]int{1, 2, 3}), want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.query.AverageBy(func(value int) int { return value * 2 })
			if tt.wantErr {
				if err != gophinq.ErrNoElements {
					t.Errorf("AverageBy() error = %v, want %v", err, gophinq.ErrNoElements)
				}
				if got != 0 {
					t.Errorf("AverageBy() = %v, want 0", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("AverageBy() error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("AverageBy() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAverageByCallsSelectorOncePerElementOnEachEnumeration(t *testing.T) {
	type item struct {
		value int
	}
	source := []item{{value: 1}, {value: 2}, {value: 3}}
	original := slices.Clone(source)
	calls := 0
	query := gophinq.From(source)

	selector := func(value item) int64 {
		calls++
		return int64(value.value * 10)
	}
	for range 2 {
		got, err := query.AverageBy(selector)
		if err != nil {
			t.Fatalf("AverageBy() error = %v, want nil", err)
		}
		if got != 20 {
			t.Errorf("AverageBy() = %v, want 20", got)
		}
	}
	if calls != 2*len(source) {
		t.Errorf("selector called %d times, want %d", calls, 2*len(source))
	}
	if !slices.Equal(source, original) {
		t.Errorf("source after AverageBy() = %v, want unchanged %v", source, original)
	}
}

func TestAverageByPanicsImmediatelyOnNilSelector(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
	}{
		{name: "nonempty", query: gophinq.From([]int{1})},
		{name: "empty", query: gophinq.From([]int{})},
		{name: "zero-value query"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("AverageBy(nil) did not panic")
				}
			}()
			tt.query.AverageBy[int](nil)
		})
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

var sumBenchmarkResult int

func BenchmarkSum(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		sumBenchmarkResult = gophinq.Sum(query)
	}
}

var sumByBenchmarkResult int

func BenchmarkSumBy(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	selector := func(value int) int { return value + 1 }
	b.ReportAllocs()

	for b.Loop() {
		sumByBenchmarkResult = query.SumBy(selector)
	}
}

var averageBenchmarkResult float64

func BenchmarkAverage(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		averageBenchmarkResult, _ = gophinq.Average(query)
	}
}

var averageByBenchmarkResult float64

func BenchmarkAverageBy(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	selector := func(value int) int { return value + 1 }
	b.ReportAllocs()

	for b.Loop() {
		averageByBenchmarkResult, _ = query.AverageBy(selector)
	}
}
