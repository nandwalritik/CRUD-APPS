package repository

import (
	"context"
	db "crudgo/db/generated"
	"crudgo/models"
)

type UserRepository struct {
	Queries *db.Queries
}

func (r *UserRepository) Create(user db.User) error {
	_, err := r.Queries.CreateUser(
		context.Background(),
		db.CreateUserParams{
			Name:  user.Name,
			Email: user.Email,
		},
	)
	return err
}

func (r *UserRepository) GetUsers() ([]db.User, error) {
	return r.Queries.ListUsers(context.Background())
}

func (r *UserRepository) GetUserByID(id int) (db.User, error) {
	return r.Queries.GetUserByID(context.Background(), int32(id))
}

func (r *UserRepository) Update(user models.User) (db.User, error) {
	updatedUser, err := r.Queries.UpdateUser(
		context.Background(),
		db.UpdateUserParams{
			ID:    int32(user.ID),
			Name:  user.Name,
			Email: user.Email,
		},
	)
	return updatedUser, err
}

func (r *UserRepository) Delete(id int) error {
	err := r.Queries.DeleteUser(
		context.Background(),
		int32(id),
	)
	return err
}
