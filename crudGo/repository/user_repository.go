package repository

import (
	"crudgo/models"
	"database/sql"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Create(user models.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users(name,email) VALUES($1,$2)",
		user.Name,
		user.Email,
	)

	return err
}

func (r *UserRepository) GetUsers() ([]models.User, error) {
	rows, err := r.DB.Query(
		"SELECT * from users",
	)
	if err != nil {
		return []models.User{}, err
	}
	var results []models.User
	for rows.Next() {
		var user models.User
		rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
		)
		results = append(results, user)
	}
	return results, nil
}

func (r *UserRepository) Update(user models.User) error {
	_, err := r.DB.Exec(
		"UPDATE users SET name=$1, email=$2 WHERE id=$3",
		user.Name,
		user.Email,
		user.ID,
	)
	return err
}

func (r *UserRepository) Delete(user models.User) error {
	_, err := r.DB.Exec(
		"DELETE FROM users WHERE id=$1",
		user.ID,
	)
	return err
}
