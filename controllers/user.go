package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sec_2/models"
	"strconv"
)

type userController struct{}

func newUserController() *userController {
	return &userController{}
}

// ServeHTTP implements http.Handler for /users endpoint
func (uc *userController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("Request: %s %s?%s\n", r.Method, r.URL.Path, r.URL.RawQuery)

	switch r.Method {
	case http.MethodGet:
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			http.Error(w, "Missing 'id' parameter", http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid 'id'", http.StatusBadRequest)
			return
		}
		uc.get(id, w)
	case http.MethodPost:
		uc.post(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (uc *userController) post(w http.ResponseWriter, r *http.Request) {
	u, err := uc.parseRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u, err = models.AddUser(u)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	encodeUserResponseAsJSON(u, w)
}

func (uc *userController) get(id int, w http.ResponseWriter) {
	u, err := models.GetUserByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	encodeUserResponseAsJSON(u, w)
}

func (uc *userController) parseRequest(r *http.Request) (models.User, error) {
	var u models.User
	err := json.NewDecoder(r.Body).Decode(&u)
	return u, err
}

func encodeUserResponseAsJSON(v interface{}, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

