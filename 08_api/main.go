package main

// REST API do notatek na samym net/http, bez frameworkow
//
// odpalanie: go run ./08_api   (albo z innym portem: go run ./08_api -port 9000)
//
// testowanie z drugiego terminala (w PowerShellu curl.exe, bo samo curl to alias):
//   curl.exe localhost:8080/notes
//   curl.exe -X POST localhost:8080/notes -d "{\"title\":\"zakupy\",\"body\":\"mleko\"}"
//   curl.exe localhost:8080/notes/1
//   curl.exe -X PATCH localhost:8080/notes/1 -d "{\"done\":true}"
//   curl.exe "localhost:8080/notes?done=true"
//   curl.exe -X DELETE localhost:8080/notes/1
//
// testy: go test ./08_api -v

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	port := flag.String("port", "8080", "port serwera")
	flag.Parse()

	api := &API{store: NewStore()}
	api.store.Create("pierwsza notatka", "dodana przy starcie zeby lista nie byla pusta")

	srv := &http.Server{
		Addr:         ":" + *port,
		Handler:      api.routes(),
		ReadTimeout:  5 * time.Second, // domyslnie timeoutow nie ma wcale!
		WriteTimeout: 10 * time.Second,
	}

	// GRACEFUL SHUTDOWN - Ctrl+C nie ubija od razu, tylko daje dokonczyc zapytania
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		log.Printf("serwer na http://localhost:%s", *port)
		// ListenAndServe blokuje, dlatego w goroutine
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done() // czekam na Ctrl+C
	log.Println("zamykanie...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("blad przy zamykaniu:", err)
	}
	log.Println("koniec")
}
