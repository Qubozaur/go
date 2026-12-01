package main

// kilka plikow w jednym folderze = jedna paczka, widza nawzajem swoje funkcje i typy
// (nawet te z malej litery), nie trzeba nic importowac

import (
	"errors"
	"slices"
	"sync"
	"time"
)

var ErrNotFound = errors.New("nie znaleziono")

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// Store trzyma notatki w pamieci (po restarcie znikaja, baza danych bedzie kiedys)
// serwer HTTP obsluguje kazde zapytanie w osobnej goroutine,
// wiec bez mutexa bylby wyscig na mapie
type Store struct {
	mu     sync.RWMutex // RW: wielu moze czytac naraz, pisac tylko jeden
	notes  map[int]Note
	nextID int
}

func NewStore() *Store {
	return &Store{notes: make(map[int]Note), nextID: 1}
}

func (s *Store) All() []Note {
	s.mu.RLock() // blokada do czytania
	defer s.mu.RUnlock()

	list := make([]Note, 0, len(s.notes)) // make zeby w JSON bylo [] a nie null
	for _, n := range s.notes {
		list = append(list, n)
	}
	slices.SortFunc(list, func(a, b Note) int { return a.ID - b.ID })
	return list
}

func (s *Store) Get(id int) (Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	return n, nil
}

func (s *Store) Create(title, body string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := Note{ID: s.nextID, Title: title, Body: body, CreatedAt: time.Now()}
	s.notes[n.ID] = n
	s.nextID++
	return n
}

func (s *Store) SetDone(id int, done bool) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	n, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	n.Done = done // n to kopia z mapy, trzeba wlozyc z powrotem
	s.notes[id] = n
	return n, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.notes[id]; !ok {
		return ErrNotFound
	}
	delete(s.notes, id)
	return nil
}
