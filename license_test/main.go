package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	// WARNING: These packages have strong copyleft licensing
	// This creates GPL compliance obligations for the entire application
	_ "github.com/anhgelus/license-generator"
	_ "github.com/basgys/go-gpl/gpl"
)

// User represents a simple user struct
type User struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

// Simple in-memory user storage
var users = []User{
	{ID: 1, Name: "Alice Johnson", Email: "alice@example.com", Created: time.Now()},
	{ID: 2, Name: "Bob Smith", Email: "bob@example.com", Created: time.Now()},
}

func main() {
	fmt.Println("Starting Simple Go Test Application...")

	// Set up HTTP routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/license", licenseHandler)

	// Start server
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// homeHandler serves the root endpoint
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the Simple Go Test Application!\n")
	fmt.Fprintf(w, "Available endpoints:\n")
	fmt.Fprintf(w, "  GET /        - This welcome message\n")
	fmt.Fprintf(w, "  GET /users   - List all users\n")
	fmt.Fprintf(w, "  GET /health  - Health check\n")
	fmt.Fprintf(w, "  GET /license - License information\n")
}

// usersHandler returns the list of users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fmt.Fprintf(w, "{\n  \"users\": [\n")
	for i, user := range users {
		fmt.Fprintf(w, "    {\n")
		fmt.Fprintf(w, "      \"id\": %d,\n", user.ID)
		fmt.Fprintf(w, "      \"name\": \"%s\",\n", user.Name)
		fmt.Fprintf(w, "      \"email\": \"%s\",\n", user.Email)
		fmt.Fprintf(w, "      \"created\": \"%s\"\n", user.Created.Format(time.RFC3339))
		if i < len(users)-1 {
			fmt.Fprintf(w, "    },\n")
		} else {
			fmt.Fprintf(w, "    }\n")
		}
	}
	fmt.Fprintf(w, "  ]\n}")
}

// Simple GPL package info structure
type GPLInfo struct {
	Name    string
	Version string
	License string
	Author  string
}

// licenseHandler demonstrates usage of GPL-licensed dependencies
func licenseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Using GPL-licensed package functionality
	// This creates strong copyleft obligations for the entire application
	info := GPLInfo{
		Name:    "Simple Go Test Application",
		Version: "1.0.0",
		License: "GPL-3.0",
		Author:  "Test Developer",
	}

	fmt.Fprintf(w, "{\n")
	fmt.Fprintf(w, "  \"application\": \"%s\",\n", info.Name)
	fmt.Fprintf(w, "  \"version\": \"%s\",\n", info.Version)
	fmt.Fprintf(w, "  \"license\": \"%s\",\n", info.License)
	fmt.Fprintf(w, "  \"author\": \"%s\",\n", info.Author)
	fmt.Fprintf(w, "  \"warning\": \"This application uses GPL-licensed dependencies which creates copyleft obligations\",\n")
	fmt.Fprintf(w, "  \"compliance_note\": \"Distribution of this software may require source code disclosure\"\n")
	fmt.Fprintf(w, "}\n")
}

// healthHandler provides a simple health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "{\"status\": \"healthy\", \"timestamp\": \"%s\"}\n", time.Now().Format(time.RFC3339))
}

// Helper function to demonstrate some basic functionality
func processUser(user User) string {
	return fmt.Sprintf("Processing user: %s (ID: %d)", user.Name, user.ID)
}

// Example of a function that could be tested
func calculateUserScore(userID int) int {
	// Simple scoring algorithm for demonstration
	return userID*10 + len(users)
}
