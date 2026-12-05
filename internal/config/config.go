package config

import (
	"os"
)

const (
	defaultGRPCAddr     = ":9090"
	defaultHTTPAddr     = ":8080"
	defaultMovieBaseURL = "https://homeworksite.site"
)

type Config struct {
	MovieBaseURL string
	HTTPAddr     string
	GRPCAddr     string
}

func LoadConfig() *Config {
	return &Config{
		envOr("MOVIE_BASE_URL", defaultMovieBaseURL),
		envOr("HTTP_ADDR", defaultHTTPAddr),
		envOr("GRPC_ADDR", defaultGRPCAddr),
	}
}

func envOr(name, value string) string {
	v, ok := os.LookupEnv(name)
	if !ok {
		return value
	}
	return v
}
