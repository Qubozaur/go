package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// GENERYKI (od Go 1.18) - jedna funkcja dla wielu typow
// wczesniej trzeba bylo pisac findMax dla int, osobno dla float itd.

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// wlasny constraint - lista typow
// ~ znaczy ze tez typy ktore "pod spodem" sa intem, np type Wiek int
type Number interface {
	~int | ~int64 | ~float32 | ~float64
}

func Sum[T Number](nums []T) T {
	var total T // zero value dla T
	for _, n := range nums {
		total += n
	}
	return total
}

// dwa parametry typu - wejscie T, wyjscie U (jak map() w pythonie)
func Map[T, U any](items []T, f func(T) U) []U {
	result := make([]U, 0, len(items))
	for _, item := range items {
		result = append(result, f(item))
	}
	return result
}

func Filter[T any](items []T, keep func(T) bool) []T {
	var result []T
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

// GENERYCZNY STRUCT - stos
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}

type Wiek int

func main() {
	fmt.Println("--- Max ---")
	fmt.Println(Max(3, 7))
	fmt.Println(Max(2.5, 1.1))
	fmt.Println(Max("ala", "kot")) // stringi tez sa Ordered
	// fmt.Println(Max(3, 2.5)) // nie skompiluje sie - T musi byc jeden

	fmt.Println("--- Sum ---")
	fmt.Println(Sum([]int{1, 2, 3}))
	fmt.Println(Sum([]float64{1.5, 2.5}))
	fmt.Println(Sum([]Wiek{20, 22, 25})) // dziala dzieki ~int

	fmt.Println("--- Map / Filter ---")
	names := []string{"kuba", "ola", "bartek", "ewa"}
	upper := Map(names, strings.ToUpper)
	lengths := Map(names, func(s string) int { return len(s) })
	fmt.Println(upper, lengths)

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	even := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println(even)

	fmt.Println("--- Stack ---")
	var st Stack[string]
	st.Push("a")
	st.Push("b")
	st.Push("c")
	for st.Len() > 0 {
		v, _ := st.Pop()
		fmt.Print(v, " ")
	}
	fmt.Println()
	_, ok := st.Pop()
	fmt.Println("pop z pustego:", ok)

	// standardowa biblioteka ma juz duzo gotowego, nie trzeba pisac samemu
	fmt.Println("--- slices / maps ---")
	s := []int{5, 2, 8, 1, 9}
	slices.Sort(s)
	fmt.Println(s)
	fmt.Println(slices.Contains(s, 8), slices.Index(s, 8))
	fmt.Println(slices.Max(s), slices.Min(s))
	idx, found := slices.BinarySearch(s, 5)
	fmt.Println("binary search 5:", idx, found)

	capitals := map[string]string{"France": "Paris", "Japan": "Tokyo", "Italy": "Rome"}
	keys := slices.Sorted(maps.Keys(capitals)) // mapy nie maja kolejnosci, dlatego sort
	fmt.Println(keys)

	type Person struct {
		Name string
		Age  int
	}
	people := []Person{{"Kuba", 22}, {"Ola", 19}, {"Bartek", 30}}
	slices.SortFunc(people, func(a, b Person) int {
		return cmp.Compare(a.Age, b.Age)
	})
	fmt.Println(people)
}
