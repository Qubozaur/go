package main

import (
	"fmt"
	"strings"
)

// METODY - value receiver vs pointer receiver

type Counter struct {
	value int
}

// value receiver - dostaje KOPIE, zmiana nie wychodzi na zewnatrz
func (c Counter) IncrementCopy() {
	c.value++
}

// pointer receiver - zmienia oryginal (jak incementByRef z kursu)
func (c *Counter) Increment() {
	c.value++
}

// EMBEDDING - zamiast dziedziczenia, Go nie ma klas

type Animal struct {
	Name string
}

func (a Animal) Describe() string {
	return "To jest " + a.Name
}

type Dog struct {
	Animal // wbudowany struct, Dog "dostaje" pola i metody Animal
	Breed  string
}

func (d Dog) Bark() string {
	return d.Name + " robi hau hau"
}

// STRINGER - jak __str__ w pythonie, fmt.Println sam to wola

type Book struct {
	Title  string
	Author string
	Pages  int
}

func (b Book) String() string {
	return fmt.Sprintf("\"%s\" - %s (%d stron)", b.Title, b.Author, b.Pages)
}

// VARIADIC - dowolna ilosc argumentow, jak *args

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// CLOSURES - funkcja ktora pamieta zmienne z zewnatrz

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func applyToAll(nums []int, f func(int) int) []int {
	result := make([]int, 0, len(nums))
	for _, n := range nums {
		result = append(result, f(n))
	}
	return result
}

// DEFER / PANIC / RECOVER

func deferOrder() {
	// defer odpala sie na koncu funkcji, w odwrotnej kolejnosci (stos LIFO)
	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3")
	fmt.Println("srodek funkcji")
}

func safeDivide(a, b int) (result int, err error) {
	// recover dziala tylko w defer, lapie panic jak try/except
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("zlapany panic: %v", r)
		}
	}()
	result = a / b // b == 0 -> panic: integer divide by zero
	return result, nil
}

// TYPE SWITCH - sprawdzanie typu w interface{} / any

func whatIsIt(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string o dlugosci %d", len(x))
	case bool:
		return fmt.Sprintf("bool: %t", x)
	case []int:
		return fmt.Sprintf("slice intow, %d elementow", len(x))
	default:
		return fmt.Sprintf("nie wiem co to: %T", x)
	}
}

func main() {
	fmt.Println("--- receivers ---")
	c := Counter{}
	c.IncrementCopy()
	fmt.Println("po IncrementCopy:", c.value) // 0
	c.Increment()
	c.Increment()
	fmt.Println("po Increment x2:", c.value) // 2
	// Go samo robi (&c).Increment() wiec nie trzeba pisac &

	fmt.Println("--- embedding ---")
	d := Dog{Animal: Animal{Name: "Burek"}, Breed: "kundel"}
	fmt.Println(d.Describe()) // metoda z Animal
	fmt.Println(d.Bark())
	fmt.Println(d.Name, d.Animal.Name) // to samo

	fmt.Println("--- stringer ---")
	b := Book{Title: "Hail Mary", Author: "Andy Weir", Pages: 476}
	fmt.Println(b)
	fmt.Printf("%v | %+v\n", b, Animal{Name: "kot"})

	fmt.Println("--- variadic ---")
	fmt.Println(sum())
	fmt.Println(sum(1, 2, 3))
	nums := []int{4, 5, 6}
	fmt.Println(sum(nums...)) // rozpakowanie slice'a

	fmt.Println("--- closures ---")
	next := makeCounter()
	fmt.Println(next(), next(), next()) // 1 2 3
	other := makeCounter()
	fmt.Println(other()) // 1, osobny licznik

	squared := applyToAll([]int{1, 2, 3, 4}, func(n int) int { return n * n })
	fmt.Println(squared)

	upper := strings.Map(func(r rune) rune {
		if r == 'a' {
			return 'A'
		}
		return r
	}, "banana")
	fmt.Println(upper)

	fmt.Println("--- defer ---")
	deferOrder()

	fmt.Println("--- panic/recover ---")
	if r, err := safeDivide(10, 2); err == nil {
		fmt.Println("10/2 =", r)
	}
	if _, err := safeDivide(10, 0); err != nil {
		fmt.Println(err)
	}

	fmt.Println("--- type switch ---")
	for _, v := range []any{42, "kuba", true, []int{1, 2}, 3.14} {
		fmt.Println(whatIsIt(v))
	}

	// type assertion z ok, bez ok jest panic jak typ sie nie zgadza
	var x any = "tekst"
	s, ok := x.(string)
	fmt.Println(s, ok)
	n, ok := x.(int)
	fmt.Println(n, ok) // 0 false
}
