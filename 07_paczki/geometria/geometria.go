// Package geometria - moja pierwsza wlasna paczka.
//
// komentarz nad "package" to dokumentacja paczki, widac ja w: go doc ./07_paczki/geometria
package geometria

import (
	"errors"
	"fmt"
	"math"
)

// zasada: Duza litera = eksportowane (widac z innych paczek), mala = prywatne

// ErrZlyWymiar zwracany jak ktos poda ujemny albo zerowy wymiar.
var ErrZlyWymiar = errors.New("wymiar musi byc wiekszy od zera")

// licznik stworzonych figur, z malej litery wiec z main sie do niego nie dobiore
var utworzone int

// init odpala sie sam, raz, zanim ruszy main (nie wola sie go recznie)
func init() {
	fmt.Println("[geometria] init() - paczka zaladowana")
}

// Figura to wszystko co ma pole i obwod.
type Figura interface {
	Pole() float64
	Obwod() float64
}

// Kolo - pole Promien eksportowane, mozna tworzyc Kolo{Promien: 2} z zewnatrz.
type Kolo struct {
	Promien float64
}

func (k Kolo) Pole() float64  { return math.Pi * k.Promien * k.Promien }
func (k Kolo) Obwod() float64 { return 2 * math.Pi * k.Promien }

// Prostokat ma prywatne pola, wiec da sie go zrobic tylko przez NowyProstokat.
// dzieki temu nie da sie stworzyc prostokata z ujemnym bokiem (enkapsulacja jak w OOP)
type Prostokat struct {
	a, b float64
}

// NowyProstokat to "konstruktor" - w Go to po prostu funkcja New...
func NowyProstokat(a, b float64) (*Prostokat, error) {
	if a <= 0 || b <= 0 {
		return nil, fmt.Errorf("NowyProstokat(%v, %v): %w", a, b, ErrZlyWymiar)
	}
	utworzone++
	return &Prostokat{a: a, b: b}, nil
}

func (p *Prostokat) Pole() float64  { return p.a * p.b }
func (p *Prostokat) Obwod() float64 { return 2 * (p.a + p.b) }

// Boki to "getter", bo pola sa prywatne.
func (p *Prostokat) Boki() (float64, float64) { return p.a, p.b }

// SumaPol liczy laczne pole dowolnych figur.
func SumaPol(figury ...Figura) float64 {
	var suma float64
	for _, f := range figury {
		suma += f.Pole()
	}
	return suma
}

// IleUtworzonych zwraca ile prostokatow powstalo przez NowyProstokat.
func IleUtworzonych() int {
	return utworzone
}
