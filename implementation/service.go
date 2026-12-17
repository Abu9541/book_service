package implementation

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"example.com/book-service/book"
)

type service struct {
	repository book.Repository
}

func NewService(repository book.Repository) book.Service {
	return &service{repository: repository}
}

func (s *service) Create(ctx context.Context, b book.Book) (string, error) {
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)

	if b.Title == "" || b.Author == "" || b.Price < 0 || b.Stock < 0 {
		return "", book.ErrInvalidBook
	}

	b.ID = uuid.New().String()
	b.InStock = b.Stock > 0

	if err := s.repository.CreateBook(ctx, b); err != nil {
		return "", err
	}

	return b.ID, nil
}

func (s *service) GetByID(ctx context.Context, id string) (book.Book, error) {
	return s.repository.GetBookByID(ctx, id)
}

func (s *service) UpdateStock(ctx context.Context, id string, delta int) error {
	return s.repository.UpdateBookStock(ctx, id, delta)
}
