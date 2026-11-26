package kalkulator

import (
	"errors"
	"testing"
)

// plik musi konczyc sie na _test.go, funkcja zaczynac od Test i brac *testing.T
// nie ma assertow jak w pytest, robi sie zwyklym if + t.Errorf

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Errorf("Add(2, 3) = %d, chcialem 5", got)
	}
}

// TABLE DRIVEN TESTS - najpopularniejszy styl w Go
func TestIsPrime(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{"ujemna", -7, false},
		{"zero", 0, false},
		{"jeden", 1, false},
		{"dwa", 2, true},
		{"siedem", 7, true},
		{"dziewiec", 9, false},
		{"duza pierwsza", 7919, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // subtest, widac osobno w -v
			if got := IsPrime(tt.n); got != tt.want {
				t.Errorf("IsPrime(%d) = %v, chcialem %v", tt.n, got, tt.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 4)
	if err != nil {
		t.Fatalf("nie spodziewalem sie bledu: %v", err) // Fatal konczy test od razu
	}
	if got != 2.5 {
		t.Errorf("Divide(10, 4) = %v, chcialem 2.5", got)
	}

	_, err = Divide(1, 0)
	if !errors.Is(err, ErrDivByZero) {
		t.Errorf("chcialem ErrDivByZero, dostalem %v", err)
	}
}

func TestReverse(t *testing.T) {
	tests := map[string]string{
		"abc":   "cba",
		"":      "",
		"kajak": "kajak",
		"żółw":  "włóż", // tu by sie wysypalo na bajtach
	}
	for in, want := range tests {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, chcialem %q", in, got, want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	if !IsPalindrome("Kobyla ma maly bok") {
		t.Error("to powinien byc palindrom")
	}
	if IsPalindrome("golang") {
		t.Error("golang to nie palindrom")
	}
}

// BENCHMARK - go test ./05_testy -bench .
func BenchmarkIsPrime(b *testing.B) {
	for b.Loop() {
		IsPrime(7919)
	}
}
