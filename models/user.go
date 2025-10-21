package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type User struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
	Age  int    `json:"Age"`
}

var (
	nextID = 1
	mu     sync.Mutex
)

// AddUser assigns an ID and saves the user JSON to users_saved/{id}.txt
func AddUser(u User) (User, error) {
	if u.ID != 0 {
		return User{}, errors.New("New User must not include id or it must be set to zero")
	}

	// assign ID safely
	mu.Lock()
	u.ID = nextID
	nextID++
	mu.Unlock()

	// ensure directory exists
	dir := "users_saved"
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return User{}, fmt.Errorf("failed to create dir: %v", err)
	}

	// marshal JSON
	data, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return User{}, fmt.Errorf("failed to marshal user: %v", err)
	}

	// write file users_saved/{id}.txt
	filePath := filepath.Join(dir, fmt.Sprintf("%d.txt", u.ID))
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return User{}, fmt.Errorf("failed to write file: %v", err)
	}

	return u, nil
}

// GetUserByID reads users_saved/{id}.txt and unmarshals the JSON into a User
func GetUserByID(id int) (User, error) {
	filePath := filepath.Join("users_saved", fmt.Sprintf("%d.txt", id))
	data, err := os.ReadFile(filePath)
	if err != nil {
		return User{}, fmt.Errorf("User with ID '%v' not found", id)
	}

	var u User
	if err := json.Unmarshal(data, &u); err != nil {
		return User{}, fmt.Errorf("failed to unmarshal user data: %v", err)
	}
	return u, nil
}
