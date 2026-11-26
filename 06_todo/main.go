package main

// MINI PROJEKT na koniec - lista todo w terminalu, zapis do JSONa
// laczy: structy, slice, bledy, pliki, json, flagi
//
// go run ./06_todo -add "nauczyc sie go"
// go run ./06_todo -list
// go run ./06_todo -done 1
// go run ./06_todo -del 1

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

const fileName = "todos.json"

type Todo struct {
	ID        int       `json:"id"` // tagi mowia jak pole nazwac w JSONie
	Task      string    `json:"task"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type TodoList []Todo

func load() (TodoList, error) {
	data, err := os.ReadFile(fileName)
	if errors.Is(err, os.ErrNotExist) {
		return TodoList{}, nil // brak pliku = pusta lista, to nie blad
	}
	if err != nil {
		return nil, fmt.Errorf("czytanie pliku: %w", err)
	}
	var list TodoList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("zly json: %w", err)
	}
	return list, nil
}

func (l TodoList) save() error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)
}

func (l *TodoList) add(task string) {
	nextID := 1
	if len(*l) > 0 {
		nextID = (*l)[len(*l)-1].ID + 1
	}
	*l = append(*l, Todo{ID: nextID, Task: task, CreatedAt: time.Now()})
}

func (l TodoList) find(id int) (int, error) {
	for i, t := range l {
		if t.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("nie ma zadania o id %d", id)
}

func (l TodoList) complete(id int) error {
	i, err := l.find(id)
	if err != nil {
		return err
	}
	l[i].Done = true // slice wskazuje na ta sama tablice, wiec zmiana zostaje
	return nil
}

func (l *TodoList) remove(id int) error {
	i, err := l.find(id)
	if err != nil {
		return err
	}
	*l = append((*l)[:i], (*l)[i+1:]...)
	return nil
}

func (l TodoList) print() {
	if len(l) == 0 {
		fmt.Println("brak zadan, mozna odpoczac")
		return
	}
	for _, t := range l {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Printf("[%s] %d. %s  (%s)\n", mark, t.ID, t.Task, t.CreatedAt.Format("02.01 15:04"))
	}
}

func run() error {
	add := flag.String("add", "", "dodaj zadanie")
	done := flag.Int("done", 0, "oznacz zadanie jako zrobione (id)")
	del := flag.Int("del", 0, "usun zadanie (id)")
	list := flag.Bool("list", false, "pokaz zadania")
	flag.Parse()

	todos, err := load()
	if err != nil {
		return err
	}

	switch {
	case *add != "":
		todos.add(*add)
		fmt.Println("dodano:", *add)
	case *done > 0:
		if err := todos.complete(*done); err != nil {
			return err
		}
		fmt.Println("zrobione:", *done)
	case *del > 0:
		if err := todos.remove(*del); err != nil {
			return err
		}
		fmt.Println("usunieto:", *del)
	case *list:
		todos.print()
		return nil
	default:
		flag.Usage()
		return nil
	}

	return todos.save()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "blad:", err)
		os.Exit(1)
	}
}
