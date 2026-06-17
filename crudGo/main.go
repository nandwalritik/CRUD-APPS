package main

import (
	"crudgo/db"
	sqlcdb "crudgo/db/generated"
	"crudgo/handlers"
	"crudgo/repository"
	"net/http"
)

func main() {
	conn := db.Connect()
	defer conn.Close()

	queries := sqlcdb.New(conn)

	repo := &repository.UserRepository{
		Queries: queries,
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
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetUserByID(w, r)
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
