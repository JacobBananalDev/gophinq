package gophinq_test

import (
	"slices"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func TestToSlice(t *testing.T) {
	tests := []struct {
		name  string
		query gophinq.Query[int]
		want  []int
	}{
		{
			name:  "values",
			query: gophinq.From([]int{1, 2, 3, 4, 5}),
			want:  []int{1, 2, 3, 4, 5},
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
			name:  "zero value query",
			query: gophinq.Query[int]{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.query.ToSlice()
			if !slices.Equal(got, tt.want) {
				t.Errorf("ToSlice() = %v, want %v", got, tt.want)
			}
			if tt.want == nil && got != nil {
				t.Errorf("ToSlice() = %#v, want nil", got)
			}
		})
	}
}

func TestToSliceRepeatedCallsReturnIndependentSlices(t *testing.T) {
	source := []int{1, 2, 3}
	query := gophinq.From(source)

	first := query.ToSlice()
	second := query.ToSlice()
	if !slices.Equal(first, source) {
		t.Fatalf("first result = %v, want %v", first, source)
	}
	if !slices.Equal(second, source) {
		t.Fatalf("second result = %v, want %v", second, source)
	}

	first[0] = 99

	if second[0] != 1 {
		t.Errorf("second result changed after modifying first result: got %d, want 1", second[0])
	}
	if source[0] != 1 {
		t.Errorf("source changed after modifying result: got %d, want 1", source[0])
	}
}

var sliceSink []int

func BenchmarkToSlice(b *testing.B) {
	query := gophinq.From(make([]int, 1024))
	b.ReportAllocs()

	for b.Loop() {
		sliceSink = query.ToSlice()
	}
}
