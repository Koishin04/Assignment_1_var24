package catalog

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]Book),
		nextID: 1,
	}
}

func (s *MemoryStore) Add(b Book) (int, error) {
	if strings.TrimSpace(b.Title) == "" {
		return 0, errors.New("add: title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return 0, errors.New("add: author must not be empty")
	}
	if b.Year < 1450 || b.Year > 2026 {
		return 0, errors.New("add: year must be between 1450 and 2026")
	}

	b.ID = s.nextID
	b.Available = true
	s.books[b.ID] = cloneBook(b)
	s.nextID++
	return b.ID, nil
}

func (s *MemoryStore) Get(id int) (Book, error) {
	b, ok := s.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return cloneBook(b), nil
}

func (s *MemoryStore) List() []Book {
	books := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		books = append(books, cloneBook(b))
	}
	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})
	return books
}

func (s *MemoryStore) Update(b Book) error {
	if _, ok := s.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	s.books[b.ID] = cloneBook(b)
	return nil
}

func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(s.books, id)
	return nil
}

func cloneBook(b Book) Book {
	b.Tags = slices.Clone(b.Tags)
	return b
}

func Search(s Store, query string) []Book {
	query = strings.ToLower(query)
	var matches []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), query) ||
			strings.Contains(strings.ToLower(b.Author), query) {
			matches = append(matches, b)
		}
	}
	return matches
}

func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			ids := index[tag]
			if len(ids) == 0 || ids[len(ids)-1] != b.ID {
				index[tag] = append(ids, b.ID)
			}
		}
	}
	return index
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}

	b.Available = false
	if err := s.Update(b); err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	return nil
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}

	b.Available = true
	if err := s.Update(b); err != nil {
		return fmt.Errorf("return: %w", err)
	}
	return nil
}