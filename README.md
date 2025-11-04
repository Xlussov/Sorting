# Sorting Algorithms in Go

This repository demonstrates several **sorting algorithms** written in **Go** with support for **generics** and **custom comparison functions**.

---

## 📘 Implemented Algorithms

- **Bubble Sort**
- **Selection Sort**
- **Insertion Sort**
- **Quick Sort**

All algorithms share the same interface and accept a comparison function `less(i, j T) bool`, which defines the sorting order and logic.

---

## 🧠 How It Works

Each function takes a slice of any comparable type and a custom comparator:

```go
sorting.BubbleSort(arr, func(a, b int) bool { return a < b })
```

The `less` function allows you to define **ascending**, **descending**, or **custom** ordering for complex types.

---

## 🚀 Run Example

```bash
go run ./cmd/main.go
```

---

## 🧪 Run Tests

```bash
go test ./...
```

---

## 🧩 Examples

### 1. Integers
```go
nums := []int{5, 2, 9, 1, 7}
sorted := sorting.QuickSort(nums, func(a, b int) bool { return a < b })
fmt.Println(sorted) // [1 2 5 7 9]
```

### 2. Floats
```go
floats := []float64{3.14, 2.71, 1.41}
sorted := sorting.BubbleSort(floats, func(a, b float64) bool { return a < b })
fmt.Println(sorted) // [1.41 2.71 3.14]
```

### 3. Strings by Length
```go
words := []string{"banana", "kiwi", "apple"}
sorted := sorting.SelectionSort(words, func(a, b string) bool { return len(a) < len(b) })
fmt.Println(sorted) // [kiwi apple banana]
```

### 4. Booleans
```go
bools := []bool{true, false, true, false}
sorted := sorting.InsertionSort(bools, func(a, b bool) bool { return !a && b })
fmt.Println(sorted) // [false false true true]
```

### 5. Structs
```go
type Person struct {
    Name string
    Age  int
}

people := []Person{
    {"Alice", 25},
    {"Bob", 30},
    {"Charlie", 20},
}

sorted := sorting.QuickSort(people, func(a, b Person) bool { return a.Age < b.Age })
fmt.Println(sorted)
// [{Charlie 20} {Alice 25} {Bob 30}]
```

---

### 🧩 Custom Logic Example

You can even define sorting logic that combines multiple fields:

```go
sorted := sorting.QuickSort(people, func(a, b Person) bool {
    if a.Age == b.Age {
        return a.Name < b.Name
    }
    return a.Age < b.Age
})
```

---

© 2025 Danil Xlussov — minimalistic Go sorting library with custom comparison support.
