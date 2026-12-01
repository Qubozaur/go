package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// httptest - testowanie handlerow BEZ odpalania prawdziwego serwera
// NewRequest robi sztuczne zapytanie, NewRecorder zapisuje odpowiedz

func newTestAPI() http.Handler {
	return (&API{store: NewStore()}).routes()
}

func do(t *testing.T, h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper() // jak test padnie, pokaze linijke z testu a nie z tej funkcji
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGet(t *testing.T) {
	h := newTestAPI()

	rec := do(t, h, "POST", "/notes", `{"title":"test","body":"tresc"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d, chcialem 201, body: %s", rec.Code, rec.Body)
	}
	var created Note
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "test" {
		t.Errorf("zla notatka: %+v", created)
	}

	rec = do(t, h, "GET", "/notes/1", "")
	if rec.Code != http.StatusOK {
		t.Errorf("GET status %d", rec.Code)
	}
}

func TestBledy(t *testing.T) {
	h := newTestAPI()

	tests := []struct {
		name   string
		method string
		url    string
		body   string
		want   int
	}{
		{"brak title", "POST", "/notes", `{"body":"x"}`, http.StatusBadRequest},
		{"zly json", "POST", "/notes", `{title`, http.StatusBadRequest},
		{"nieznane pole", "POST", "/notes", `{"title":"a","xd":1}`, http.StatusBadRequest},
		{"nie ma notatki", "GET", "/notes/99", "", http.StatusNotFound},
		{"id nie liczba", "GET", "/notes/abc", "", http.StatusBadRequest},
		{"patch bez done", "PATCH", "/notes/1", `{}`, http.StatusBadRequest},
		{"delete nieistniejacej", "DELETE", "/notes/5", "", http.StatusNotFound},
		{"zla metoda", "PUT", "/notes", "", http.StatusMethodNotAllowed}, // router sam to robi
		{"zly filtr", "GET", "/notes?done=moze", "", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.url, tt.body)
			if rec.Code != tt.want {
				t.Errorf("%s %s -> %d, chcialem %d", tt.method, tt.url, rec.Code, tt.want)
			}
		})
	}
}

func TestDoneIFiltr(t *testing.T) {
	h := newTestAPI()
	do(t, h, "POST", "/notes", `{"title":"a"}`)
	do(t, h, "POST", "/notes", `{"title":"b"}`)

	rec := do(t, h, "PATCH", "/notes/2", `{"done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH status %d", rec.Code)
	}

	rec = do(t, h, "GET", "/notes?done=true", "")
	var notes []Note
	json.NewDecoder(rec.Body).Decode(&notes)
	if len(notes) != 1 || notes[0].ID != 2 {
		t.Errorf("filtr done=true zwrocil %+v", notes)
	}

	rec = do(t, h, "DELETE", "/notes/1", "")
	if rec.Code != http.StatusNoContent {
		t.Errorf("DELETE status %d", rec.Code)
	}
	rec = do(t, h, "GET", "/notes", "")
	json.NewDecoder(rec.Body).Decode(&notes)
	if len(notes) != 1 {
		t.Errorf("po usunieciu powinna zostac 1, jest %d", len(notes))
	}
}
