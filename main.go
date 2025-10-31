package main

import (
	"fmt"

	"github.com/Xlussov/Sorting/sorting"
)

type Person struct {
	Name string
	Age  int
}

func main() {
	ints := []int{5, 2, 9, 1, 7}
	sortedInts := sorting.InsertionSort(ints, func(i, j int) bool {
		return i < j
	})
	fmt.Println(sortedInts)

	// floats := []float64{3.14, 2.71, 1.41, 0.99}
	// sortedFloats := sorting.BubbleSort(floats, func(i, j float64) bool {
	// 	return i < j
	// })
	// fmt.Println(sortedFloats)

	// strings := []string{"banana", "apple", "cherry", "kiwi"}
	// sortedStrings := sorting.BubbleSort(strings, func(i, j string) bool {
	// 	return len(i) < len(j)
	// })
	// fmt.Println(sortedStrings)

	// bools := []bool{true, false, true, false}
	// sortedBools := sorting.BubbleSort(bools, func(i, j bool) bool {
	// 	return !i && j
	// })
	// fmt.Println(sortedBools)

	// people := []Person{
	// 	{"Alice", 25},
	// 	{"Bob", 30},
	// 	{"Charlie", 20},
	// 	{"Gorge", 74},
	// 	{"Harryson", 1},
	// 	{"Lide", 37},
	// }
	// sortedPeople := sorting.BubbleSort(people, func(i, j Person) bool {
	// 	return i.Age < j.Age
	// })
	// fmt.Println(sortedPeople)

}
