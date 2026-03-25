package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

var authors = make(map[int]models.Author)
var nextAuthorID = 1

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var list []models.Author
	for _, a := range authors {
		list = append(list, a)
	}

	json.NewEncoder(w).Encode(list)
}

func AddAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author

	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if author.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}

	author.ID = nextAuthorID
	nextAuthorID++

	authors[author.ID] = author

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
