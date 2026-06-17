package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	sqlcdb "crudgo/db/generated"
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
	var user sqlcdb.User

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
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	var user models.User
	json.NewDecoder(r.Body).Decode(&user)
	user.ID = id
	updatedUser, err := h.Repo.Update(user)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(updatedUser)
}

func (h *UserHandler) GetUserByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	user, err := h.Repo.GetUserByID(id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) DeleteUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	err = h.Repo.Delete(id)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			500,
		)
		return
	}
	w.WriteHeader(200)
}
