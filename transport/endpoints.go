package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/book-service/book"
)

type CreateRequest struct {
	Book book.Book
}

type CreateResponse struct {
	ID string `json:"id"`
}

type GetByIDRequest struct {
	ID string
}

type GetByIDResponse struct {
	Book book.Book `json:"book"`
}

type UpdateStockRequest struct {
	ID    string
	Delta int
}

type UpdateStockResponse struct{}

type Endpoints struct {
	Create      endpoint.Endpoint
	GetByID     endpoint.Endpoint
	UpdateStock endpoint.Endpoint
}

func MakeEndpoints(s book.Service) Endpoints {
	return Endpoints{
		Create:      makeCreateEndpoint(s),
		GetByID:     makeGetByIDEndpoint(s),
		UpdateStock: makeUpdateStockEndpoint(s),
	}
}

func makeCreateEndpoint(s book.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateRequest)

		id, err := s.Create(ctx, req.Book)
		if err != nil {
			return nil, err
		}

		return CreateResponse{ID: id}, nil
	}
}

func makeGetByIDEndpoint(s book.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetByIDRequest)

		b, err := s.GetByID(ctx, req.ID)
		if err != nil {
			return nil, err
		}

		return GetByIDResponse{Book: b}, nil
	}
}

func makeUpdateStockEndpoint(s book.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(UpdateStockRequest)

		if err := s.UpdateStock(ctx, req.ID, req.Delta); err != nil {
			return nil, err
		}

		return UpdateStockResponse{}, nil
	}
}
