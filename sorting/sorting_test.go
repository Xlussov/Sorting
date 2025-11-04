package sorting

import (
	"reflect"
	"testing"
)

type TestCase[T comparable] struct {
	name   string
	input  []T
	expect []T
}

var intsCase = []TestCase[int]{
	{"simple", []int{5, 2, 9, 1, 7}, []int{1, 2, 5, 7, 9}},
	{"already sorted", []int{1, 2, 3}, []int{1, 2, 3}},
	{"empty slice", []int{}, []int{}},
	{"from 1 element", []int{42}, []int{42}},
	{"with duplicates", []int{2, 1, 2, 1}, []int{1, 1, 2, 2}},
}

var float64Case = []TestCase[float64]{
	{"simple", []float64{3.14, 2.71, 1.41, 0.99}, []float64{0.99, 1.41, 2.71, 3.14}},
	{"already sorted", []float64{1.1, 2.2, 3.3}, []float64{1.1, 2.2, 3.3}},
	{"empty slice", []float64{}, []float64{}},
	{"from 1 element", []float64{42.42}, []float64{42.42}},
	{"negative numbers", []float64{-3.5, 0.0, -1.2}, []float64{-3.5, -1.2, 0.0}},
}

var stringCase = []TestCase[string]{
	{"by length", []string{"banana", "apple", "kiwi"}, []string{"kiwi", "apple", "banana"}},
	{"equal length", []string{"aaa", "bbb", "cc"}, []string{"cc", "aaa", "bbb"}},
	{"empty slice", []string{}, []string{}},
	{"from 1 element", []string{"solo"}, []string{"solo"}},
	{"mixed", []string{"x", "yyyy", "zz"}, []string{"x", "zz", "yyyy"}},
}

var boolCase = []TestCase[bool]{
	{"simple", []bool{true, false, true, false}, []bool{false, false, true, true}},
	{"all true", []bool{true, true, true}, []bool{true, true, true}},
	{"all false", []bool{false, false}, []bool{false, false}},
	{"empty slice", []bool{}, []bool{}},
	{"from 1 element", []bool{true}, []bool{true}},
}

type Person struct {
	Name string
	Age  int
}

var structCase = []TestCase[Person]{
	{
		"by age",
		[]Person{{"Alice", 25}, {"Bob", 30}, {"Charlie", 20}},
		[]Person{{"Charlie", 20}, {"Alice", 25}, {"Bob", 30}},
	},
	{
		"empty slice",
		[]Person{},
		[]Person{},
	},
	{
		"from 1 element",
		[]Person{{"Solo", 99}},
		[]Person{{"Solo", 99}},
	},
	{
		"same age",
		[]Person{{"Ann", 20}, {"Bob", 20}, {"Chris", 19}},
		[]Person{{"Chris", 19}, {"Ann", 20}, {"Bob", 20}},
	},
}

type SortFunc[T comparable] func([]T, func(T, T) bool) []T

type SortFuncs[T comparable] struct {
	name string
	fn   SortFunc[T]
}

func runTests[T comparable](t *testing.T, cases []TestCase[T], less func(T, T) bool) {
	sortFuncs := []SortFuncs[T]{
		{"BubbleSort", BubbleSort[T]},
		{"SelectionSort", SelectionSort[T]},
		{"InsertionSort", InsertionSort[T]},
		{"QuickSorting", QuickSort[T]},
	}

	for _, s := range sortFuncs {
		t.Run(s.name, func(t *testing.T) {
			for _, tt := range cases {
				t.Run(tt.name, func(t *testing.T) {
					got := s.fn(tt.input, less)
					if !reflect.DeepEqual(got, tt.expect) {
						t.Errorf("got: %v, want: %v", got, tt.expect)
					}
				})
			}
		})
	}
}

func TestAllSorting(t *testing.T) {
	runTests(t, intsCase, func(i, j int) bool { return i < j })
	runTests(t, float64Case, func(i, j float64) bool { return i < j })
	runTests(t, stringCase, func(i, j string) bool { return len(i) < len(j) })
	runTests(t, boolCase, func(i, j bool) bool { return !i && j })
	runTests(t, structCase, func(i, j Person) bool { return i.Age < j.Age })
}
