package main

import (
	moviev1 "GO_education/api/gen/movie/v1"
	"GO_education/internal/config"
	"GO_education/internal/movie"
	"GO_education/internal/stand"
	"GO_education/internal/transport/grpcapi"
	"GO_education/internal/transport/httpapi"
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.LoadConfig()
	svc := movie.NewService(stand.NewClient(cfg.MovieBaseURL))

	h := httpapi.NewHandler(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /load-movies", h.LoadMovies)
	mux.HandleFunc("GET /last-movie", h.LastID)
	mux.Handle("GET /swagger/", httpapi.SwaggerHandler())

	grpcSrv := grpc.NewServer()
	moviev1.RegisterMoviesServiceServer(grpcSrv, grpcapi.NewServer(svc))
	reflection.Register(grpcSrv)

	go func() {
		lis, err := net.Listen("tcp", cfg.GRPCAddr)
		if err != nil {
			log.Printf("grpc listen: %v", err)
			return
		}
		log.Printf("gRPC listening on %s", cfg.GRPCAddr)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Printf("grpc serve: %v", err)
		}
	}()

	log.Printf("HTTP listening on: %s", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, mux))
}
