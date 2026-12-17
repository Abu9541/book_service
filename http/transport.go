package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"

	"example.com/book-service/book"
	"example.com/book-service/transport"
)

var (
	errInvalidJSON  = errors.New("invalid JSON request body")
	errMissingDelta = errors.New("delta is required")
)

func NewHandler(endpoints transport.Endpoints) http.Handler {
	router := mux.NewRouter()

	options := []kithttp.ServerOption{
		kithttp.ServerErrorEncoder(encodeError),
	}

	router.Handle("/books", kithttp.NewServer(
		endpoints.Create,
		decodeCreateRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodPost)

	router.Handle("/books/{id}", kithttp.NewServer(
		endpoints.GetByID,
		decodeGetByIDRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodGet)

	router.Handle("/books/{id}/stock", kithttp.NewServer(
		endpoints.UpdateStock,
		decodeUpdateStockRequest,
		encodeResponse,
		options...,
	)).Methods(http.MethodPatch)

	return router
}

func decodeCreateRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req transport.CreateRequest

	if err := json.NewDecoder(r.Body).Decode(&req.Book); err != nil {
		return nil, errInvalidJSON
	}

	return req, nil
}

func decodeGetByIDRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.GetByIDRequest{ID: mux.Vars(r)["id"]}, nil
}

func decodeUpdateStockRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var body struct {
		Delta *int `json:"delta"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, errInvalidJSON
	}
	if body.Delta == nil {
		return nil, errMissingDelta
	}

	return transport.UpdateStockRequest{
		ID:    mux.Vars(r)["id"],
		Delta: *body.Delta,
	}, nil
}

func encodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if _, ok := response.(transport.CreateResponse); ok {
		w.WriteHeader(http.StatusCreated)
	}

	return json.NewEncoder(w).Encode(response)
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, errInvalidJSON),
		errors.Is(err, errMissingDelta),
		errors.Is(err, book.ErrInvalidBook):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, book.ErrBookNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, book.ErrInsufficientStock),
		errors.Is(err, book.ErrStockOverflow):
		status = http.StatusConflict
		message = err.Error()
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
