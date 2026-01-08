package main

import (
	"fmt"
	"goAuth/config"
	"goAuth/handlers"
	"goAuth/middlewares"
	"net/http"
)

func main() {
	config.ConnectDatabase()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /signup", handlers.SignUpHandler)
	mux.HandleFunc("POST /login", handlers.LoginHandler)

	profileHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		fmt.Fprintf(w, "Welcome! Your User ID is: %v", userID)
	})

	mux.Handle("GET /profile", middlewares.AuthMiddleware(profileHandler))

	fmt.Println("Server starting on :3000...")
	err := http.ListenAndServe(":3000", mux)
	if err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}
