package gophinq_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/JacobBananalDev/gophinq"
)

func ExampleFrom() {
	query := gophinq.From([]int{1, 2, 3})
	fmt.Println(query.ToSlice())
	// Output: [1 2 3]
}

func TestFromObservesSourceChangesAcrossEnumerations(t *testing.T) {
	source := []int{1, 2, 3}
	query := gophinq.From(source)

	source[1] = 4
	if got, want := query.ToSlice(), []int{1, 4, 3}; !slices.Equal(got, want) {
		t.Errorf("first ToSlice() = %v, want %v", got, want)
	}

	source[1] = 5
	if got, want := query.ToSlice(), []int{1, 5, 3}; !slices.Equal(got, want) {
		t.Errorf("second ToSlice() = %v, want %v", got, want)
	}
}

var querySink gophinq.Query[int]

func BenchmarkFrom(b *testing.B) {
	source := make([]int, 1024)
	b.ReportAllocs()

	for b.Loop() {
		querySink = gophinq.From(source)
	}
}
