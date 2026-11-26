# Notatki z Go (po kursie podstaw)

Podstawy sa w `main.go` (zmienne, petle, funkcje, structy, mapy, interfejsy, errors.New).
Dalej kazdy temat w osobnym folderze, odpalanie: `go run ./01_metody` itd.

## 01_metody
- `func (c Counter) X()` dostaje kopie, `func (c *Counter) X()` zmienia oryginal
- jak choc jedna metoda ma pointer receiver, to najlepiej wszystkie
- Go nie ma klas ani dziedziczenia, jest embedding (wkladasz struct w struct)
- metoda `String() string` dziala jak `__str__` w pythonie
- `...int` = `*args`, a `slice...` rozpakowuje slice
- closure pamieta zmienne z funkcji w ktorej powstala
- `defer` odpala sie na koncu funkcji, w odwrotnej kolejnosci
- `panic` + `recover` (tylko w defer) to cos jak wyjatki, ale NIE do zwyklych bledow

## 02_bledy
- `fmt.Errorf("kontekst: %w", err)` opakowuje blad
- `errors.Is(err, ErrX)` sprawdza czy gdzies w srodku jest ten blad (`==` nie zadziala po opakowaniu)
- `errors.As(err, &ptr)` wyciaga konkretny typ bledu z polami
- `errors.Join` laczy kilka bledow w jeden
- wiadomosci bledow z malej litery, bez kropki

## 03_generyki
- `func Max[T cmp.Ordered](a, b T) T`, jedna funkcja dla int, float, string
- `~int` to tez typy zbudowane na int (`type Wiek int`)
- generyczne structy: `Stack[T any]`
- paczki `slices` i `maps` maja juz Sort, Contains, Max, Keys itd., nie pisac samemu

## 04_goroutines
- `go f()` odpala goroutine, `sync.WaitGroup` czeka az skoncza
- kanal bez bufora blokuje, dopoki druga strona nie odbierze
- `close(ch)` robi ten co wysyla, `for v := range ch` konczy sie po close
- `select` czeka na pierwszy gotowy kanal, z `time.After` mozna zrobic timeout
- worker pool: kanal `jobs` + kilku workerow + kanal `results`
- wspolna mapa/zmienna z kilku goroutines -> `sync.Mutex`, inaczej crash
- `context.WithTimeout` do przerywania dlugich operacji

## 05_testy
- plik `*_test.go`, funkcja `TestXxx(t *testing.T)`
- `go test ./05_testy -v`, benchmarki: `go test ./05_testy -bench .`
- table driven tests + `t.Run` dla subtestow
- `t.Errorf` leci dalej, `t.Fatalf` konczy test od razu
- stringi to bajty, do znakow (polskie litery!) trzeba `[]rune`

## 06_todo (mini projekt)
- todo w terminalu: `-add`, `-list`, `-done`, `-del`
- `encoding/json` + tagi `json:"nazwa"`, `os.ReadFile` / `os.WriteFile`, `flag`
- `errors.Is(err, os.ErrNotExist)`, jak pliku nie ma, startuje z pusta lista

## Do zrobienia nastepnym razem
- `net/http`: prosty serwer REST
- paczki i moduly (wlasna paczka importowana w main)
- `go run -race` (na windowsie potrzebny gcc)
