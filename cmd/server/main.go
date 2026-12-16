package main

import (
	"log"
	"log/slog"
	"net/http"

	localhttp "github.com/rizwanmohamedkareem/job-service/internal/delivery/http"
	"github.com/rizwanmohamedkareem/job-service/internal/delivery/http/middleware"
)

func main() {
	slog.Info("Starting server...")
	router := localhttp.NewRouter()

	hlr := middleware.Chain(
		router,
		middleware.RequestIdGenerator,
		middleware.Logger,
		middleware.Recoverer,
	)

	log.Fatal(http.ListenAndServe(":8080", hlr))

	slog.Info("Stopping server...")
}
