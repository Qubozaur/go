// Package kalkulator - proste funkcje zeby nauczyc sie testow w Go.
// odpalanie: go test ./05_testy -v
package kalkulator

import (
	"errors"
	"strings"
)

var ErrDivByZero = errors.New("dzielenie przez zero")

// funkcje z duzej litery sa eksportowane (publiczne), z malej prywatne w paczce

func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Reverse odwraca string po runach a nie bajtach, inaczej polskie znaki sie psuja
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func IsPalindrome(s string) bool {
	s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return s == Reverse(s)
}
