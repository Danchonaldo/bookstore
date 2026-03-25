package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

var categories = make(map[int]models.Category)
var nextCategoryID = 1

func GetCategories(w http.ResponseWriter, r *http.Request) {
	var list []models.Category

	for _, c := range categories {
		list = append(list, c)
	}

	json.NewEncoder(w).Encode(list)
}

func AddCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if category.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}

	category.ID = nextCategoryID
	nextCategoryID++

	categories[category.ID] = category

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}
