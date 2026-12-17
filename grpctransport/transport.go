package grpctransport

import (
	"context"
	"errors"

	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	bookv1 "example.com/book-service/api/book/v1"
	"example.com/book-service/book"
	"example.com/book-service/transport"
)

type server struct {
	bookv1.UnimplementedBookServiceServer

	create      kitgrpc.Handler
	getByID     kitgrpc.Handler
	updateStock kitgrpc.Handler
}

func NewServer(endpoints transport.Endpoints) bookv1.BookServiceServer {
	return &server{
		create: kitgrpc.NewServer(
			endpoints.Create,
			decodeCreateRequest,
			encodeCreateResponse,
		),
		getByID: kitgrpc.NewServer(
			endpoints.GetByID,
			decodeGetByIDRequest,
			encodeGetByIDResponse,
		),
		updateStock: kitgrpc.NewServer(
			endpoints.UpdateStock,
			decodeUpdateStockRequest,
			encodeUpdateStockResponse,
		),
	}
}

func (s *server) Create(
	ctx context.Context,
	req *bookv1.CreateBookRequest,
) (*bookv1.CreateBookResponse, error) {
	_, response, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}

	return response.(*bookv1.CreateBookResponse), nil
}

func (s *server) GetByID(
	ctx context.Context,
	req *bookv1.GetBookByIDRequest,
) (*bookv1.GetBookByIDResponse, error) {
	_, response, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}

	return response.(*bookv1.GetBookByIDResponse), nil
}

func (s *server) UpdateStock(
	ctx context.Context,
	req *bookv1.UpdateStockRequest,
) (*bookv1.UpdateStockResponse, error) {
	_, response, err := s.updateStock.ServeGRPC(ctx, req)
	if err != nil {
		return nil, encodeError(err)
	}

	return response.(*bookv1.UpdateStockResponse), nil
}

func decodeCreateRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*bookv1.CreateBookRequest)

	stock := int(req.GetStock())
	if int64(stock) != req.GetStock() {
		return nil, status.Error(codes.InvalidArgument, "stock is out of range")
	}

	return transport.CreateRequest{
		Book: book.Book{
			Title:  req.GetTitle(),
			Author: req.GetAuthor(),
			Price:  req.GetPrice(),
			Stock:  stock,
		},
	}, nil
}

func decodeGetByIDRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*bookv1.GetBookByIDRequest)
	return transport.GetByIDRequest{ID: req.GetId()}, nil
}

func decodeUpdateStockRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*bookv1.UpdateStockRequest)

	delta := int(req.GetDelta())
	if int64(delta) != req.GetDelta() {
		return nil, status.Error(codes.InvalidArgument, "delta is out of range")
	}

	return transport.UpdateStockRequest{
		ID:    req.GetId(),
		Delta: delta,
	}, nil
}

func encodeCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	result := response.(transport.CreateResponse)
	return &bookv1.CreateBookResponse{Id: result.ID}, nil
}

func encodeGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	b := response.(transport.GetByIDResponse).Book

	return &bookv1.GetBookByIDResponse{
		Book: &bookv1.Book{
			Id:      b.ID,
			Title:   b.Title,
			Author:  b.Author,
			Price:   b.Price,
			Stock:   int64(b.Stock),
			InStock: b.InStock,
		},
	}, nil
}

func encodeUpdateStockResponse(_ context.Context, _ interface{}) (interface{}, error) {
	return &bookv1.UpdateStockResponse{}, nil
}

func encodeError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}

	switch {
	case errors.Is(err, book.ErrBookNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, book.ErrInvalidBook):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, book.ErrInsufficientStock),
		errors.Is(err, book.ErrStockOverflow):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
