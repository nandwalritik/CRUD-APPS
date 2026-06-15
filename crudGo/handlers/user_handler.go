package handlers

import (
	"encoding/json"
	"net/http"

	"crudgo/models"
	"crudgo/repository"
)

type UserHandler struct {
	Repo *repository.UserRepository
}

func (h *UserHandler) CreateUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	var user models.User

	json.NewDecoder(r.Body).Decode(&user)

	err := h.Repo.Create(user)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			500,
		)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)

}

func (h *UserHandler) GetUsers(
	w http.ResponseWriter,
	r *http.Request,
) {
	results, err := h.Repo.GetUsers()

	if err != nil {
		http.Error(
			w,
			err.Error(),
			500,
		)
		return
	}
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(results)
}

func (h *UserHandler) UpdateUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	var user models.User
	json.NewDecoder(r.Body).Decode(&user)
	err := h.Repo.Update(user)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			500,
		)
		return
	}
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) DeleteUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	var user models.User
	json.NewDecoder(r.Body).Decode(&user)
	err := h.Repo.Delete(user)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			500,
		)
		return
	}
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(user)
}
