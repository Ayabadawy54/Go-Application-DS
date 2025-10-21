package controllers

import (
	"fmt"
	"net/http"
)

// RegisterControllers registers all routes
func RegisterControllers() {
	uc := newUserController()
	http.Handle("/users", uc)
	fmt.Println("Registered /users endpoint")
}

