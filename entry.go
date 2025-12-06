package main

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ItaloYt/Book-Catalog-Manager/books"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// Open/creates database
	db, err := gorm.Open(sqlite.Open("books.db"), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("FATAL: Failed to open database: %v\n", err))
	}

	ctx := context.Background()
	
	db.AutoMigrate(&books.Book{})

	// Sets database and context for books handler
	books.Set(db, ctx)

	// Creates and configure http server
	mime.AddExtensionType(".html", "text/html")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(res http.ResponseWriter, req *http.Request) {
		http.ServeFile(res, req, "index.html")
	})

	mux.HandleFunc("/api/books", books.Handler)
	mux.HandleFunc("/api/books/", books.Handler)

	server := http.Server {
		Addr: ":8080",
		Handler: mux,
	}

	go func() {
		switch err := server.ListenAndServe(); err {
		case http.ErrServerClosed:
			return
		default:
			panic(fmt.Sprintf("FATAL: Failed to listen and serve server: %v\n", err))
		}
	}()

	fmt.Printf("Starting server at http://localhost:8080\n")

	// Handles the interrupt and terminate signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	_ = <-stop

	// Shutdown the server.
	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("ERROR: Failed to shutdown server: %v\n", err)
	}
}
