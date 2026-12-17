package book

import "context"

type Book struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Author  string  `json:"author"`
	Price   float64 `json:"price"`
	Stock   int     `json:"stock"`
	InStock bool    `json:"in_stock"`
}

type Service interface {
	Create(ctx context.Context, b Book) (string, error)
	GetByID(ctx context.Context, id string) (Book, error)
	UpdateStock(ctx context.Context, id string, delta int) error
}

type Repository interface {
	CreateBook(ctx context.Context, b Book) error
	GetBookByID(ctx context.Context, id string) (Book, error)
	UpdateBookStock(ctx context.Context, id string, delta int) error
}
