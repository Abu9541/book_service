package book

import "errors"

var (
	ErrBookNotFound      = errors.New("book not found")
	ErrInvalidBook       = errors.New("title and author are required; price and stock must be non-negative")
	ErrInsufficientStock = errors.New("stock cannot become negative")
	ErrStockOverflow     = errors.New("stock is too large")
)
