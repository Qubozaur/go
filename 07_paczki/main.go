package main

// PACZKI I MODULY
//
// modul = caly projekt, opisany w go.mod (u mnie modul nazywa sie "main")
// paczka = jeden folder z plikami .go, wszystkie pliki w folderze maja ten sam "package X"
// import paczki = nazwa modulu + sciezka folderu, np. "main/07_paczki/geometria"
//
// zewnetrzne paczki:
//   go get github.com/google/uuid   -> dopisuje do go.mod, sumy kontrolne w go.sum
//   go mod tidy                     -> dodaje brakujace / usuwa nieuzywane
//   pobrane siedza w %USERPROFILE%\go\pkg\mod, nie ma node_modules ani venv
//
// odpalanie: go run ./07_paczki

import (
	"errors"
	"fmt"

	"github.com/google/uuid" // zewnetrzna paczka z githuba

	"main/07_paczki/geometria"
	"main/07_paczki/internal/kolory"
	// alias: geo "main/07_paczki/geometria" -> wtedy pisze sie geo.Kolo
	// przydaje sie jak dwie paczki maja te sama nazwe
)

func main() {
	// init() z geometria juz sie wykonal, zanim weszlismy tutaj

	fmt.Println("--- wlasna paczka ---")
	k := geometria.Kolo{Promien: 2}
	fmt.Printf("kolo: pole %.2f, obwod %.2f\n", k.Pole(), k.Obwod())

	p, err := geometria.NowyProstokat(3, 4)
	if err != nil {
		fmt.Println(err)
		return
	}
	a, b := p.Boki()
	fmt.Printf("prostokat %vx%v: pole %.0f\n", a, b, p.Pole())
	// p.a = 10 // nie skompiluje sie: p.a undefined (pole prywatne)
	// geometria.utworzone // to samo, prywatne

	_, err = geometria.NowyProstokat(0, 5)
	if errors.Is(err, geometria.ErrZlyWymiar) {
		fmt.Println(kolory.Czerwony("blad: " + err.Error()))
	}

	figury := []geometria.Figura{k, p, geometria.Kolo{Promien: 1}}
	fmt.Printf("suma pol: %.2f\n", geometria.SumaPol(figury...))
	fmt.Println("utworzone prostokaty:", geometria.IleUtworzonych())

	fmt.Println("--- internal ---")
	fmt.Println(kolory.Zielony("zielony tekst"), kolory.Zolty("zolty tekst"))

	fmt.Println("--- zewnetrzny modul (uuid) ---")
	for range 3 {
		fmt.Println(uuid.New())
	}
	id, err := uuid.Parse("nie-uuid")
	fmt.Println(id, err)
}
