package repository

import (
	"context"
	"math"
	"sync"

	"example.com/book-service/book"
)

type memoryRepository struct {
	mu    sync.RWMutex
	books map[string]book.Book
}

func NewMemoryRepository() book.Repository {
	return &memoryRepository{
		books: make(map[string]book.Book),
	}
}

func (r *memoryRepository) CreateBook(_ context.Context, b book.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.books[b.ID] = b
	return nil
}

func (r *memoryRepository) GetBookByID(_ context.Context, id string) (book.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.books[id]
	if !ok {
		return book.Book{}, book.ErrBookNotFound
	}

	return b, nil
}

func (r *memoryRepository) UpdateBookStock(_ context.Context, id string, delta int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	b, ok := r.books[id]
	if !ok {
		return book.ErrBookNotFound
	}

	if delta < -b.Stock {
		return book.ErrInsufficientStock
	}
	if delta > math.MaxInt-b.Stock {
		return book.ErrStockOverflow
	}

	b.Stock += delta
	b.InStock = b.Stock > 0
	r.books[id] = b

	return nil
}
