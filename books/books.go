package books

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type Book struct {
	Id string `json:"id" gorm:"column:id;primaryKey"`
	Title string `json:"title" gorm:"column:title"`
	Author string `json:"author" gorm:"column:author"`
	PublishedYear uint `json:"published_year" gorm:"column:published_year"`
	IsAvailable bool `json:"is_available" gorm:"column:is_available"`
}

var db *gorm.DB
var ctx context.Context

// Handles /api/books and /api/books/ requests
func Handler(res http.ResponseWriter, req *http.Request) {
	// Configure CORS
	res.Header().Set("Access-Control-Allow-Origin", "*")
	res.Header().Set("Content-Type", "application/json")

	switch req.Method {
	// CORS preflight request
	case http.MethodOptions:
		res.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		res.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		res.WriteHeader(http.StatusOK)
		return
	
	// Handles the /api/books GET request
	case http.MethodGet:
		// Gets all books from database
		books, err := gorm.G[Book](db).Find(ctx)
		if err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			fmt.Printf("ERROR: Failed to find books in database: %v\n", err)
			return
		}

		// Turns the Book slice into json
		if data, err := json.Marshal(books); err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			fmt.Printf("ERROR: Failed to marshal books to json: %v\n", err)
			return
		} else {
			res.Write(data)
			return
		}

	// Handles the /api/books POST request
	case http.MethodPost:
		// Decodes the json request into a Book
		decoder := json.NewDecoder(req.Body)

		var book Book
		if err := decoder.Decode(&book); err != nil {
			res.WriteHeader(http.StatusBadRequest)
			return
		}

		// Generates a random ID that is unique within the database
		id := string(strconv.AppendUint([]byte{}, uint64(rand.Int()), 10))
		for _, err := gorm.G[Book](db).Where("id = ?", id).First(ctx); true; {
			if err == gorm.ErrRecordNotFound { break }

			if err != nil {
				res.WriteHeader(http.StatusInternalServerError)
				fmt.Printf("ERROR: Failed to verify book existance: %v\n", err)
				return
			}
		}

		// Sets the ID and creates the new Book in the database
		book.Id = id
		book.IsAvailable = true

		if err := gorm.G[Book](db).Create(ctx, &book); err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			fmt.Printf("ERROR: Failed to create book entry: %v\n", err)
			return
		}

		res.WriteHeader(http.StatusNoContent)
		return

	// Handles the /api/books/{id} DELETE request
	case http.MethodDelete:
		id := getIdFromURL(req.URL.Path)

		// Deletes the Book
		if _, err := gorm.G[Book](db).Where("id = ?", id).Delete(ctx); err != nil {
			if err == gorm.ErrRecordNotFound {
				res.WriteHeader(http.StatusBadRequest)
				return
			}

			res.WriteHeader(http.StatusInternalServerError)
			fmt.Printf("ERROR: Failed to delete book(id=%s): %v\n", id, err)
			return
		} 

		res.WriteHeader(http.StatusNoContent)
		return
	
	// Handles the /api/books/{id} PUT request
	case http.MethodPut:
		// Decodes the json request
		decoder := json.NewDecoder(req.Body)

		var fields map[string]any
		if err := decoder.Decode(&fields); err != nil {
			res.WriteHeader(http.StatusBadRequest)
			return
		}

		// Gets the updated field
		isAvailable, ok := fields["is_available"].(bool)
		if !ok {
			res.WriteHeader(http.StatusBadRequest)
			return
		}

		// Updates the Book
		id := getIdFromURL(req.URL.Path)
		if _, err := gorm.G[Book](db).Where("id = ?", id).Update(ctx, "is_available", isAvailable); err != nil {
			if err == gorm.ErrRecordNotFound {
				res.WriteHeader(http.StatusBadRequest)
				return
			}

			res.WriteHeader(http.StatusInternalServerError)
			fmt.Printf("ERROR: Failed to update book(id=%s): %v\n", id, err)
			return
		}

		res.WriteHeader(http.StatusNoContent)
		return

	default:
		res.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}

func Set(database *gorm.DB, context context.Context) {
	db = database
	ctx = context
}

func getIdFromURL(url string) string {
	return strings.TrimPrefix(url, "/api/books/")
}
