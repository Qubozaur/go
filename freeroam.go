package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

type Counter struct {
	value int
}

func (c *Counter) Increment() {
	c.value++
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func applyToAll(nums []int, f func(int) int) []int {
	result := make([]int, 0, len(nums))
	for _, n := range nums {
		result = append(result, f(n))
	}
	return result
}

func deferOrder() {
	defer fmt.Println(("defer1"))
	defer fmt.Println(("defer2"))
	fmt.Println(("srodek funkcji"))
	defer fmt.Println(("defer3"))
}

func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("zlapany panic: %v", r)
		}
	}()
	result = a / b
	return result, nil
}

func whatIsIt(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string: %s", x)
	case bool:
		return fmt.Sprintf("imt: %t", x)
	default:
		return fmt.Sprintf("nie wiem co to: %T", x)
	}
}

// var ErrNotFound = errors.New("Nie znaleziono")
// var ErrEmptyName = errors.New("No name")
// var ErrAgeOutOfRAnge = errors.New("User age out of realistic range")
// var ErrDivByZero = errors.New("Divison by zero error")

// type ValidationError struct {
// 	Field string
// 	Value int
// }

// func (e *ValidationError) Error() string {
// 	return fmt.Sprintf("Zle pole %s: %d", e.Field, e.Value)
// }

// type User struct {
// 	ID   int
// 	Name string
// 	Age  int
// }

// var users = map[int]User{
// 	1: {ID: 1, Name: "Kuba", Age: 22},
// 	2: {ID: 2, Name: "Amelia", Age: 21},
// }

// func findUser(id int) (User, error) {
// 	u, ok := users[id]
// 	if !ok {
// 		return User{}, fmt.Errorf("findUser(%d): %w", id, ErrNotFound)
// 	}
// 	return u, nil
// }

// func validateUser(u User) error {
// 	var errs []error
// 	if u.Name == "" {
// 		errs = append(errs, ErrEmptyName)
// 	}
// 	if u.Age < 0 || u.Age > 150 {
// 		// errs = append(errs, &ValidationError{Field: "Age", Value: u.Age})
// 		errs = append(errs, ErrAgeOutOfRAnge)
// 	}
// 	return errors.Join(errs...)
// }

func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func isPalindorme(s string) bool {
	s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return s == Reverse(s)
}

type Number interface {
	~int | ~int64 | ~float64
}

// func Sum[T Number](nums ...T) T {
// 	var total T
// 	for _, n := range nums {
// 		total += n
// 	}
// 	return total
// }

func Contains[T comparable](s []T, x T) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// type User struct {
// 	ID       int      `json:"id"`
// 	Name     string   `json:"name"`
// 	Email    string   `json:"email, omitempty"`
// 	Password string   `json:"-"`
// 	Tags     []string `json:"tags"`
// 	internal int
// }

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Cześć!")
}

type Store[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]V
}

func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{items: make(map[K]V)}
}

func (s *Store[K, V]) Get(k K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.items[k]
	return v, ok
}

func (s *Store[K, V]) Set(k K, v V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[k] = v
}

func (s *Store[K, V]) Delete(k K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[k]; !ok {
		return false
	}
	delete(s.items, k)
	return true
}

func (s *Store[K, V]) All() []V {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]V, 0, len(s.items))
	for _, v := range s.items {
		out = append(out, v)
	}
	return out
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON[T any](r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&v)
	return v, err
}

type server struct {
	users  *Store[int, User]
	nextID atomic.Int64 // bezpieczny licznik dla wielu goroutine
}

func (s *server) listUsers(w http.ResponseWriter, r *http.Request) {
	users := s.users.All()
	// mapa nie ma kolejności, więc sortujemy po ID
	slices.SortFunc(users, func(a, b User) int { return cmp.Compare(a.ID, b.ID) })
	writeJSON(w, http.StatusOK, users)
}

func (s *server) getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id musi być liczbą")
		return
	}
	u, ok := s.users.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "nie ma takiego użytkownika")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) {
	in, err := decodeJSON[createUserRequest](r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "niepoprawny JSON: "+err.Error())
		return
	}
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "pole name jest wymagane")
		return
	}
	u := User{
		ID:    int(s.nextID.Add(1)),
		Name:  in.Name,
		Email: in.Email,
	}
	s.users.Set(u.ID, u)
	writeJSON(w, http.StatusCreated, u)
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id musi być liczbą")
		return
	}
	if !s.users.Delete(id) {
		return
	}
	if !s.users.Delete(id) {
		writeError(w, http.StatusNotFound, "nie ma takiego użytkownika")
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204: sukces bez body
}

// func main() {

// s := &server{users: NewStore[int, User]()}

// mux := http.NewServeMux()
// mux.HandleFunc("GET /users", s.listUsers)
// mux.HandleFunc("GET /users/{id}", s.getUser)
// mux.HandleFunc("POST /users", s.createUser)
// mux.HandleFunc("DELETE /users/{id}", s.deleteUser)

// log.Println("serwer na http://localhost:8080")
// log.Fatal(http.ListenAndServe(":8080", mux))

// mux := http.NewServeMux()
// mux.HandleFunc("GET /hello", hello)

// log.Println("serwer na http://localhost:8080")
// log.Fatal(http.ListenAndServe(":8080", mux))

// 	u := User{ID: 1, Name: "Ala", Password: "tajne"}

// 	data, err := json.Marshal(u)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	fmt.Println(string(data))
// fmt.Println(Contains([]string{"a", "b"}, "b")) // true
// fmt.Println(Max("ala", "kot"))                 // kot

// fmt.Print(sum(3, 2, 3, 4))
// squared := applyToAll([]int{1, 2, 3, 4}, func(n int) int { return n * n })
// fmt.Println(squared)

// deferOrder()

// if r, err := safeDivide(10, 2); err == nil {
// 	fmt.Println("10/2=", r)
// }

// co_to := whatIsIt("siema")
// fmt.Println(co_to)

// _, err := findUser(5)
// fmt.Println(err)

// err := validateUser(User{Name: "", Age: 200})
// fmt.Println(err)

// pal := isPalindorme("kajak")
// fmt.Println(pal)

// sem := make(chan struct{}, 3)
// var wg sync.WaitGroup

// for i := 1; i <= 10; i++ {
// 	wg.Add(1)
// 	go func(id int) {
// 		defer wg.Done()

// 		sem <- struct{}{}
// 		defer func() { <-sem }()

// 		fmt.Println("start", id)
// 		time.Sleep(time.Second)
// 		fmt.Println("koniec", id)
// 	}(i)
// }
// wg.Wait()
// }
