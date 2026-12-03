package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"
)

func countWords() {
	text := "ala ma kota a kot ma ale ala lubi kota"

	counts := map[string]int{}
	for _, w := range strings.Fields(text) {
		counts[w]++
	}

	type wordCount struct {
		word  string
		count int
	}

	var list []wordCount
	for w, c := range counts {
		list = append(list, wordCount{w, c})
	}

	slices.SortFunc(list, func(a, b wordCount) int {
		if c := cmp.Compare(b.count, a.count); c != 0 {
			return c
		}
		return cmp.Compare(a.word, b.word)
	})

	for _, x := range list[:3] {
		fmt.Printf("%-5s %d\n", x.word, x.count)
	}

}

// func notifyInterface() {

// 	type Notifier interface {
// 		Send(to, msg string) error
// 	}

// 	type Email struct {
// 		From string
// 	}

// 	func (e Email) Send(to, msg string) error {
// 		fmt.Printf("[email od %s do %s] %s\n", e.From, to, msg)
// 		return nil
// 	}

// 	type SMS struct{}

// 	func (SMS) Send(to, msg string) error {
// 		if n := utf8.RuneCountInString(msg); n > 20 {
// 			return fmt.Errorf("sms do %s: wiadomość za długa (znaków: %d)", to, n)
// 		}
// 		fmt.Printf("[sms do %s] %s\n", to, msg)
// 		return nil
// 	}

// 	var _ Notifier = Email{}
// 	var _ Notifier = SMS{}

// 	func notifyAll(ns []Notifier, to, msg string) {
// 		for _, n :=range ns {
// 			if err := n.Send(to, msg); err != nil {
// 				fmt.Printf("błąd", err)
// 			}
// 		}
// 	}

// 	ns := []Notifier{
//         Email{From: "sklep@example.com"},
//         SMS{},
//     }
//     notifyAll(ns, "jan", "Twoje zamówienie zostało wysłane")
// }

var ErrInsuficientFunds = errors.New("not enough cash")

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Msg
}

type Account struct {
	balace int
}

func (a *Account) Withdraw(amount int) error {
	if amount <= 0 {
		return &ValidationError{Field: "amount", Msg: "need to be larger than zero"}
	}
	if amount > a.balace {
		return fmt.Errorf("Withdraw %d dolars: %w", amount, ErrInsuficientFunds)
	}
	a.balace -= amount
	return nil
}

func bancAccount() {
	acc := Account{balace: 100}

	for _, amount := range []int{20, 5, 500} {
		err := acc.Withdraw(amount)

		var ve *ValidationError
		switch {
		case err == nil:
			fmt.Println("Withfrawed", amount, "cash left", acc.balace)
		case errors.Is(err, ErrInsuficientFunds):
			fmt.Println("Declined:", err)
		case errors.As(err, &ve):
			fmt.Println("Wrong data type:", ve.Field+":", ve.Msg)
		default:
			fmt.Println("Unknown error", err)
		}
	}
}

type result struct {
	id  int
	dur time.Duration
	err error
}

func process(ctx context.Context, id int) result {
	dur := time.Duration(rand.IntN(3000)) * time.Millisecond

	select {
	case <-time.After(dur):
		return result{id: id, dur: dur}
	case <-ctx.Done():
		return result{id: id, err: ctx.Err()}
	}
}

func main() {
	// countWords()
	// notifyInterface()
	// bancAccount()
	ctx, cancel := context.WithTimeout(context.Background(), 5000*time.Millisecond)
	defer cancel()

	jobs := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				results <- process(ctx, id)
			}
		}()
	}

	go func() {
		for id := 1; id <= 10; id++ {
			jobs <- id
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			fmt.Printf("zadanie %2d: przerwane (%v)\n", r.id, r.err)
			continue
		}
		fmt.Printf("zadanie %2d: gotowe w %v\n", r.id, r.dur)
	}
}
