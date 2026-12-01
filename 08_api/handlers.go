package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// handler = cos co ma metode ServeHTTP(w, r), albo zwykla funkcja func(w, r)
// w - tu piszemy odpowiedz, r - zapytanie (metoda, url, body, naglowki)

type API struct {
	store *Store
}

// routes - od Go 1.22 router z biblioteki standardowej ogarnia metody i {parametry}
// wczesniej trzeba bylo brac gorilla/mux albo chi
func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", a.listNotes)
	mux.HandleFunc("POST /notes", a.createNote)
	mux.HandleFunc("GET /notes/{id}", a.getNote)
	mux.HandleFunc("PATCH /notes/{id}", a.updateNote)
	mux.HandleFunc("DELETE /notes/{id}", a.deleteNote)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	return logging(mux)
}

// MIDDLEWARE - funkcja ktora owija handler i robi cos przed/po
// (jak dekorator w pythonie / middleware we flasku)
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start))
	})
}

// --- helpery zeby nie powtarzac tego samego w kazdym handlerze ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status) // naglowki PRZED WriteHeader, potem juz za pozno
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func idFromPath(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id")) // {id} z wzorca
}

// --- handlery ---

func (a *API) listNotes(w http.ResponseWriter, r *http.Request) {
	notes := a.store.All()

	// query param: /notes?done=true
	if d := r.URL.Query().Get("done"); d != "" {
		want, err := strconv.ParseBool(d)
		if err != nil {
			writeError(w, http.StatusBadRequest, "done musi byc true/false")
			return
		}
		filtered := []Note{}
		for _, n := range notes {
			if n.Done == want {
				filtered = append(filtered, n)
			}
		}
		notes = filtered
	}
	writeJSON(w, http.StatusOK, notes)
}

type createRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (a *API) createNote(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // nieznane pola w JSONie = blad, a nie cicho ignorowane
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "zly json: "+err.Error())
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title jest wymagany")
		return
	}
	n := a.store.Create(req.Title, req.Body)
	writeJSON(w, http.StatusCreated, n) // 201 Created
}

func (a *API) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id musi byc liczba")
		return
	}
	n, err := a.store.Get(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "nie ma notatki o id "+strconv.Itoa(id))
		return
	}
	writeJSON(w, http.StatusOK, n)
}

type updateRequest struct {
	Done *bool `json:"done"` // wskaznik: da sie odroznic "nie podano" (nil) od false
}

func (a *API) updateNote(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id musi byc liczba")
		return
	}
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Done == nil {
		writeError(w, http.StatusBadRequest, `potrzebne {"done": true/false}`)
		return
	}
	n, err := a.store.SetDone(id, *req.Done)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "nie ma notatki o id "+strconv.Itoa(id))
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (a *API) deleteNote(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id musi byc liczba")
		return
	}
	if err := a.store.Delete(id); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "nie ma notatki o id "+strconv.Itoa(id))
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204, bez body
}
