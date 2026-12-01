// Package kolory - paczka w folderze internal.
//
// internal = mozna ja importowac TYLKO z wnetrza 07_paczki (i podfolderow).
// jakbym sprobowal zaimportowac ja np. w 08_api to kompilator wywali blad:
// "use of internal package ... not allowed"
package kolory

// kody ANSI do kolorowania tekstu w terminalu (Windows Terminal je ogarnia)
const (
	reset    = "\033[0m"
	zielony  = "\033[32m"
	czerwony = "\033[31m"
	zolty    = "\033[33m"
)

func Zielony(s string) string  { return zielony + s + reset }
func Czerwony(s string) string { return czerwony + s + reset }
func Zolty(s string) string    { return zolty + s + reset }
