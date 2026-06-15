package main

import (
	"crudgo/db"
	"crudgo/handlers"
	"crudgo/repository"
	"net/http"
)

func main() {
	database := db.Connect()

	repo := &repository.UserRepository{
		DB: database,
	}

	handler := &handlers.UserHandler{
		Repo: repo,
	}

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateUser(w, r)
		case http.MethodGet:
			handler.GetUsers(w, r)
		case http.MethodPut:
			handler.UpdateUser(w, r)
		case http.MethodDelete:
			handler.DeleteUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.ListenAndServe(
		":8080",
		nil,
	)
}
