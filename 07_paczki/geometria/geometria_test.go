package geometria_test // _test na koncu = testuje z zewnatrz, widze tylko to co eksportowane

import (
	"errors"
	"fmt"
	"testing"

	"main/07_paczki/geometria"
)

func TestNowyProstokat(t *testing.T) {
	p, err := geometria.NowyProstokat(3, 4)
	if err != nil {
		t.Fatal(err)
	}
	if p.Pole() != 12 || p.Obwod() != 14 {
		t.Errorf("zle pole/obwod: %v %v", p.Pole(), p.Obwod())
	}

	_, err = geometria.NowyProstokat(-1, 4)
	if !errors.Is(err, geometria.ErrZlyWymiar) {
		t.Errorf("chcialem ErrZlyWymiar, dostalem %v", err)
	}
}

// EXAMPLE - nowa rzecz: to jest test i dokumentacja naraz.
// go test porownuje to co wypisze z komentarzem Output:
// i pokazuje sie w go doc jako przyklad uzycia
func ExampleSumaPol() {
	p, _ := geometria.NowyProstokat(2, 5)
	k := geometria.Kolo{Promien: 1}
	fmt.Printf("%.2f\n", geometria.SumaPol(p, k))
	// Output: 13.14
}
