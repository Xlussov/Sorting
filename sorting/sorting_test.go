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

func testCasesRunner[T comparable](
	t *testing.T,
	cases []TestCase[T],
	sortFn func([]T) []T,
) {
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := sortFn(tt.input)
			if !reflect.DeepEqual(got, tt.expect) {
				t.Errorf("got: %v, want: %v", got, tt.expect)
			}
		})
	}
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
		// {"QuickSorting", QuickSorting[T]},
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

// func TestBubbleSort(t *testing.T) {
// 	t.Run("ints", func(t *testing.T) {
// 		testCasesRunner(t, intsCase, func(arr []int) []int {
// 			return BubbleSort(arr, func(i, j int) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("float64", func(t *testing.T) {
// 		testCasesRunner(t, float64Case, func(arr []float64) []float64 {
// 			return BubbleSort(arr, func(i, j float64) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("strings", func(t *testing.T) {
// 		testCasesRunner(t, stringCase, func(arr []string) []string {
// 			return BubbleSort(arr, func(i, j string) bool {
// 				return len(i) < len(j)
// 			})
// 		})
// 	})

// 	t.Run("bools", func(t *testing.T) {
// 		testCasesRunner(t, boolCase, func(arr []bool) []bool {
// 			return BubbleSort(arr, func(i, j bool) bool {
// 				return !i && j
// 			})
// 		})
// 	})

// 	t.Run("structs", func(t *testing.T) {
// 		testCasesRunner(t, structCase, func(arr []Person) []Person {
// 			return BubbleSort(arr, func(i, j Person) bool {
// 				return i.Age < j.Age
// 			})
// 		})
// 	})
// }

// func TestSelectionSort(t *testing.T) {
// 	t.Run("ints", func(t *testing.T) {
// 		testCasesRunner(t, intsCase, func(arr []int) []int {
// 			return SelectionSort(arr, func(i, j int) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("float64", func(t *testing.T) {
// 		testCasesRunner(t, float64Case, func(arr []float64) []float64 {
// 			return SelectionSort(arr, func(i, j float64) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("strings", func(t *testing.T) {
// 		testCasesRunner(t, stringCase, func(arr []string) []string {
// 			return SelectionSort(arr, func(i, j string) bool {
// 				return len(i) < len(j)
// 			})
// 		})
// 	})

// 	t.Run("bools", func(t *testing.T) {
// 		testCasesRunner(t, boolCase, func(arr []bool) []bool {
// 			return SelectionSort(arr, func(i, j bool) bool {
// 				return !i && j
// 			})
// 		})
// 	})

// 	t.Run("structs", func(t *testing.T) {
// 		testCasesRunner(t, structCase, func(arr []Person) []Person {
// 			return SelectionSort(arr, func(i, j Person) bool {
// 				return i.Age < j.Age
// 			})
// 		})
// 	})
// }

// func TestInsertionSort(t *testing.T) {
// 	t.Run("ints", func(t *testing.T) {
// 		testCasesRunner(t, intsCase, func(arr []int) []int {
// 			return InsertionSort(arr, func(i, j int) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("float64", func(t *testing.T) {
// 		testCasesRunner(t, float64Case, func(arr []float64) []float64 {
// 			return InsertionSort(arr, func(i, j float64) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("strings", func(t *testing.T) {
// 		testCasesRunner(t, stringCase, func(arr []string) []string {
// 			return InsertionSort(arr, func(i, j string) bool {
// 				return len(i) < len(j)
// 			})
// 		})
// 	})

// 	t.Run("bools", func(t *testing.T) {
// 		testCasesRunner(t, boolCase, func(arr []bool) []bool {
// 			return InsertionSort(arr, func(i, j bool) bool {
// 				return !i && j
// 			})
// 		})
// 	})

// 	t.Run("structs", func(t *testing.T) {
// 		testCasesRunner(t, structCase, func(arr []Person) []Person {
// 			return InsertionSort(arr, func(i, j Person) bool {
// 				return i.Age < j.Age
// 			})
// 		})
// 	})
// }

// func TestQuickSorting(t *testing.T) {
// 	t.Run("ints", func(t *testing.T) {
// 		testCasesRunner(t, intsCase, func(arr []int) []int {
// 			return QuickSorting(arr, func(i, j int) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("float64", func(t *testing.T) {
// 		testCasesRunner(t, float64Case, func(arr []float64) []float64 {
// 			return QuickSorting(arr, func(i, j float64) bool {
// 				return i < j
// 			})
// 		})
// 	})

// 	t.Run("strings", func(t *testing.T) {
// 		testCasesRunner(t, stringCase, func(arr []string) []string {
// 			return QuickSorting(arr, func(i, j string) bool {
// 				return len(i) < len(j)
// 			})
// 		})
// 	})

// 	t.Run("bools", func(t *testing.T) {
// 		testCasesRunner(t, boolCase, func(arr []bool) []bool {
// 			return QuickSorting(arr, func(i, j bool) bool {
// 				return !i && j
// 			})
// 		})
// 	})

// 	t.Run("structs", func(t *testing.T) {
// 		testCasesRunner(t, structCase, func(arr []Person) []Person {
// 			return QuickSorting(arr, func(i, j Person) bool {
// 				return i.Age < j.Age
// 			})
// 		})
// 	})
// }
