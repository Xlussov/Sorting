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
	sortByBubbleSort := sorting.BubbleSort(ints, func(i, j int) bool {
		return i < j
	})
	fmt.Println(sortByBubbleSort)

	sortBySelectionSort := sorting.SelectionSort(ints, func(i, j int) bool {
		return i < j
	})
	fmt.Println(sortBySelectionSort)

	sortByInsertionSort := sorting.InsertionSort(ints, func(i, j int) bool {
		return i < j
	})
	fmt.Println(sortByInsertionSort)

	sortByQuickSort := sorting.QuickSort(ints, func(i, j int) bool {
		return i < j
	})
	fmt.Println(sortByQuickSort)
}
