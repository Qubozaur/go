package main

import (
	"errors"
	"fmt"
	"strconv"
)

// w kursie bylo tylko errors.New, tu reszta

// SENTINEL ERROR - stały blad do porownywania
var ErrNotFound = errors.New("nie znaleziono")
var ErrEmptyName = errors.New("puste imie")

// WLASNY TYP BLEDU - wystarczy metoda Error() string
type ValidationError struct {
	Field string
	Value int
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("zle pole %s: %d", e.Field, e.Value)
}

type User struct {
	ID   int
	Name string
	Age  int
}

var users = map[int]User{
	1: {ID: 1, Name: "Kuba", Age: 22},
	2: {ID: 2, Name: "Ola", Age: 21},
}

func findUser(id int) (User, error) {
	u, ok := users[id]
	if !ok {
		// %w opakowuje blad - dodaje kontekst ale da sie dalej sprawdzic errors.Is
		return User{}, fmt.Errorf("findUser(%d): %w", id, ErrNotFound)
	}
	return u, nil
}

func validateUser(u User) error {
	var errs []error
	if u.Name == "" {
		errs = append(errs, ErrEmptyName)
	}
	if u.Age < 0 || u.Age > 150 {
		errs = append(errs, &ValidationError{Field: "Age", Value: u.Age})
	}
	// errors.Join laczy kilka bledow w jeden (nil jak lista pusta)
	return errors.Join(errs...)
}

func parseAge(s string) (int, error) {
	age, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAge: %w", err)
	}
	if age < 0 {
		return 0, &ValidationError{Field: "Age", Value: age}
	}
	return age, nil
}

func main() {
	fmt.Println("--- errors.Is ---")
	_, err := findUser(5)
	fmt.Println(err)
	// == nie zadziala bo blad jest opakowany, errors.Is przechodzi przez cala "cebule"
	fmt.Println("err == ErrNotFound:", err == ErrNotFound)
	fmt.Println("errors.Is:", errors.Is(err, ErrNotFound))

	u, err := findUser(1)
	if err == nil {
		fmt.Println("znaleziony:", u.Name)
	}

	fmt.Println("--- errors.As ---")
	for _, in := range []string{"22", "-5", "abc"} {
		age, err := parseAge(in)
		var vErr *ValidationError
		var numErr *strconv.NumError
		switch {
		case err == nil:
			fmt.Println(in, "-> ok:", age)
		case errors.As(err, &vErr):
			// As wyciaga konkretny typ bledu i mozna dobrac sie do pol
			fmt.Println(in, "-> walidacja, pole:", vErr.Field)
		case errors.As(err, &numErr):
			fmt.Println(in, "-> to nie liczba:", numErr.Num)
		}
	}

	fmt.Println("--- errors.Join ---")
	err = validateUser(User{Name: "", Age: 200})
	fmt.Println(err)
	fmt.Println("jest ErrEmptyName?", errors.Is(err, ErrEmptyName))

	if err := validateUser(User{Name: "Kuba", Age: 22}); err == nil {
		fmt.Println("user ok")
	}

	// ZASADY ktore zapamietac:
	// - blad to zwykla wartosc, zawsze if err != nil zaraz po wywolaniu
	// - dodawaj kontekst przez fmt.Errorf("cos: %w", err)
	// - panic tylko jak naprawde nie da sie dalej (bug), nie do zwyklych bledow
	// - wiadomosci bledow z malej litery i bez kropki (konwencja)
}
