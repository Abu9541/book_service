package implementation

import (
	"context"
	"testing"

	"example.com/book-service/book"
	"example.com/book-service/repository"
)

func TestStock(t *testing.T) {
	ctx := context.Background()
	s := NewService(repository.NewMemoryRepository())
	id, err := s.Create(ctx, book.Book{Title: "Dune", Author: "Herbert", Stock: 5})
	if err != nil || id == "" {
		t.Fatal(id, err)
	}
	check := func(want int) {
		t.Helper()
		b, err := s.GetByID(ctx, id)
		if err != nil || b.Stock != want || b.InStock != (want > 0) {
			t.Fatal(b, err)
		}
	}
	check(5)
	if err := s.UpdateStock(ctx, id, -5); err != nil {
		t.Fatal(err)
	}
	check(0)
	if err := s.UpdateStock(ctx, id, -1); err != book.ErrInsufficientStock {
		t.Fatal(err)
	}
	check(0)
}

func TestInvalidBook(t *testing.T) {
	s := NewService(repository.NewMemoryRepository())
	if _, err := s.Create(context.Background(), book.Book{}); err != book.ErrInvalidBook {
		t.Fatal(err)
	}
}
func lintExample() {}
