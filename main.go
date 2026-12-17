package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	bookv1 "example.com/book-service/api/book/v1"
	"example.com/book-service/grpctransport"
	bookhttp "example.com/book-service/http"
	"example.com/book-service/implementation"
	"example.com/book-service/repository"
	"example.com/book-service/transport"
)

func main() {
	httpAddr := flag.String("http.addr", "127.0.0.1:8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", "127.0.0.1:9090", "gRPC listen address")
	flag.Parse()

	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo)
	endpoints := transport.MakeEndpoints(svc)

	httpServer := &http.Server{
		Addr:              *httpAddr,
		Handler:           bookhttp.NewHandler(endpoints),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcServer := grpc.NewServer()
	bookv1.RegisterBookServiceServer(grpcServer, grpctransport.NewServer(endpoints))
	reflection.Register(grpcServer)

	httpListener, err := net.Listen("tcp", *httpAddr)
	if err != nil {
		log.Fatalf("HTTP listen: %v", err)
	}

	grpcListener, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		_ = httpListener.Close()
		log.Fatalf("gRPC listen: %v", err)
	}

	log.Printf("HTTP listening on %s", httpListener.Addr())
	log.Printf("gRPC listening on %s", grpcListener.Addr())

	go func() {
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("gRPC server: %v", err)
		}
	}()

	if err := httpServer.Serve(httpListener); err != nil {
		log.Fatalf("HTTP server: %v", err)
	}
}
