package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// GOROUTINES - lekkie "watki", odpala sie przez slowo go
// to jest glowny powod czemu ludzie biora Go

func say(msg string, wg *sync.WaitGroup) {
	defer wg.Done() // zmniejsza licznik jak funkcja sie skonczy
	for i := range 3 {
		fmt.Println(msg, i)
		time.Sleep(10 * time.Millisecond)
	}
}

// CHANNELS - rura do przesylania danych miedzy goroutines
// "nie komunikuj sie przez wspoldzielona pamiec, dziel pamiec przez komunikacje"

func producer(ch chan<- int, n int) { // chan<- = tylko wysylanie
	for i := range n {
		ch <- i * i
	}
	close(ch) // zamyka zawsze ten co WYSYLA
}

// WORKER POOL - kilku workerow bierze zadania z jednego kanalu

func worker(id int, jobs <-chan int, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		time.Sleep(time.Duration(rand.IntN(50)) * time.Millisecond) // udaje prace
		results <- fmt.Sprintf("worker %d zrobil zadanie %d", id, j)
	}
}

// MUTEX - jak juz musi byc wspolna zmienna

type SafeCounter struct {
	mu sync.Mutex
	m  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key]++
}

func slowTask(ctx context.Context) error {
	select {
	case <-time.After(500 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	fmt.Println("--- goroutines + WaitGroup ---")
	var wg sync.WaitGroup
	wg.Add(2)
	go say("ping", &wg)
	go say("pong", &wg)
	wg.Wait() // bez tego main sie konczy i goroutines gina
	// kolejnosc ping/pong za kazdym razem inna!

	fmt.Println("--- unbuffered channel ---")
	ch := make(chan string)
	go func() {
		ch <- "wiadomosc z goroutine"
	}()
	msg := <-ch // blokuje az ktos wysle
	fmt.Println(msg)

	fmt.Println("--- range po kanale ---")
	squares := make(chan int)
	go producer(squares, 6)
	for v := range squares { // konczy sie jak kanal zamkniety
		fmt.Print(v, " ")
	}
	fmt.Println()

	fmt.Println("--- buffered channel ---")
	buf := make(chan int, 3) // mozna wrzucic 3 bez czekania na odbiorce
	buf <- 1
	buf <- 2
	buf <- 3
	// buf <- 4 // deadlock! bufor pelny i nikt nie czyta
	fmt.Println(len(buf), cap(buf))
	fmt.Println(<-buf, <-buf, <-buf)

	v, ok := <-func() chan int { c := make(chan int); close(c); return c }()
	fmt.Println("czytanie z zamknietego:", v, ok) // 0 false

	fmt.Println("--- select ---")
	fast := make(chan string)
	slow := make(chan string)
	go func() { time.Sleep(20 * time.Millisecond); fast <- "szybki" }()
	go func() { time.Sleep(200 * time.Millisecond); slow <- "wolny" }()
	for range 2 {
		select { // czeka na ten kanal ktory pierwszy bedzie gotowy
		case m := <-fast:
			fmt.Println("dostalem:", m)
		case m := <-slow:
			fmt.Println("dostalem:", m)
		case <-time.After(100 * time.Millisecond):
			fmt.Println("timeout, za dlugo")
		}
	}

	fmt.Println("--- worker pool ---")
	jobs := make(chan int, 10)
	results := make(chan string, 10)
	var wg2 sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wg2.Add(1)
		go worker(id, jobs, results, &wg2)
	}
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs)
	go func() {
		wg2.Wait()
		close(results) // zamykam dopiero jak wszyscy workerzy skoncza
	}()
	for r := range results {
		fmt.Println(r)
	}

	fmt.Println("--- mutex ---")
	counter := SafeCounter{m: make(map[string]int)}
	var wg3 sync.WaitGroup
	for range 1000 {
		wg3.Go(func() { // nowsze Go: Go() = Add(1) + go + Done() w jednym
			counter.Inc("klik")
		})
	}
	wg3.Wait()
	fmt.Println("klikniecia:", counter.m["klik"]) // zawsze 1000
	// bez mutexa wynik bylby losowy albo "fatal error: concurrent map writes"
	// race detector: go run -race . (wymaga cgo/gcc na windowsie)

	fmt.Println("--- context timeout ---")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := slowTask(ctx); err != nil {
		fmt.Println("przerwane:", err)
	}
}
