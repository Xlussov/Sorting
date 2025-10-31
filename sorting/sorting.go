package sorting

import (
	"slices"
)

func BubbleSort[T comparable](arr []T, less func(i, j T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}
	sorted := slices.Clone(arr)
	for range sorted {
		swapped := false
		for j := 1; j < len(sorted); j++ {
			if less(sorted[j], sorted[j-1]) {
				swap(sorted, j, j-1)
				swapped = true
			}
		}

		if !swapped {
			break
		}
	}
	return sorted
}

// ? is stable version of selection sort. bg pappers https://www.geeksforgeeks.org/dsa/stable-selection-sort/
func SelectionSort[T comparable](arr []T, less func(i, j T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}
	sorted := slices.Clone(arr)
	for i := range sorted {
		minElIndex := i
		for j := i + 1; j < len(sorted); j++ {
			if less(sorted[j], sorted[minElIndex]) {
				minElIndex = j
			}
		}
		minEl := sorted[minElIndex]

		for k := minElIndex; k > i; k-- {
			sorted[k] = sorted[k-1]
		}

		sorted[i] = minEl
	}

	return sorted
}

func InsertionSort[T comparable](arr []T, less func(i, j T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}
	sorted := slices.Clone(arr)

	for i := range sorted {
		key := sorted[i]
		j := i - 1

		for j >= 0 && less(key, sorted[j]) {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}
	return sorted
}

func QuickSorting[T comparable](arr []T, less func(i, j T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}
	sorted := slices.Clone(arr)

	return sorted
}

func swap[T comparable](arr []T, i, j int) {
	arr[i], arr[j] = arr[j], arr[i]
}
