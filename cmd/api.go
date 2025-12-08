package main

import (
	"net/http"
	"time"

	repo "github.com/everestp/ecom-go/internal/adapters/postgresql/sqlc"
	"github.com/everestp/ecom-go/internal/orders"
	"github.com/everestp/ecom-go/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

// mount initializes and configures the chi router with all middleware and routes.
// It returns the fully configured http.Handler.
func (app *application) mount() http.Handler {
	// Create a new chi router instance.
	r := chi.NewRouter()

    // Apply standard middleware.
	r.Use(middleware.RequestID) // Adds a unique ID to the request context.
	r.Use(middleware.RealIP)    // Attempts to get the real client IP.
	r.Use(middleware.Recoverer) // Recovers from panics/crashes in handlers.
	r.Use(middleware.Logger)    // Logs request details.

    // Define Application Routes.
    // Use the app method to handle the request.
	r.Get("/health", app.healthCheckHandler)
	

	//Product handler
	productService :=products.NewService(repo.New(app.db))
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProduct)
	r.Get("/products/{productID}", productHandler.GetProductByID)
   
	orderService :=orders.NewService(repo.New(app.db), app.db)
	orderHandler := orders.NewHandler(orderService)
	r.Post("/orders",orderHandler.PlaceOrder)


	// Return the configured router.
	return r
}

// healthCheckHandler is the handler function for the /health endpoint.
func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
    // Set the response status code to 200 OK.
    w.WriteHeader(http.StatusOK)
    // Write a simple status message.
    _, _ = w.Write([]byte("All good for now."))
}


// run configures and starts the standard Go HTTP server.
// It uses the configured address and timeouts from the application's config.
func (app *application) run(h http.Handler) error {
    // Configure the standard Go HTTP server with specific timeouts.
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,                      // The configured chi router (http.Handler).
		WriteTimeout: time.Second * 30,       // Max duration for writing a response.
		ReadTimeout:  time.Second * 10,       // Max duration for reading request (header + body).
		IdleTimeout:  time.Minute,            // Max duration for an idle keep-alive connection.
	}

    // Start the server. This is a blocking call.
	return srv.ListenAndServe()
}



// application holds the application-wide dependencies and configuration.
// It is defined here to contain all API-related logic.
type application struct {
	config config
	// Other dependencies (e.g., db connection, logger) would be added here.
	//db drver
	db *pgx.Conn
}



// config holds the application's runtime configuration settings.
type config struct {
	addr string
	db   dbConfig
}

// dbConfig holds database connection configuration.
type dbConfig struct {
	dsn string
}


