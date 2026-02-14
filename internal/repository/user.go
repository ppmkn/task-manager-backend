package repository

import (
	"context"

	"github.com/ppmkn/task-manager-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.Query(ctx, "SELECT id, name, login, role FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User
		err := rows.Scan(&u.ID, &u.Name, &u.Login, &u.Role)
		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User

	err := r.db.QueryRow(ctx, "SELECT id, name, login, role FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Login, &user.Role)

	if err == pgx.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByLogin(ctx context.Context, login string) (*models.User, error) {
	var user models.User

	err := r.db.QueryRow(ctx, "SELECT id, name, login, password, role FROM users WHERE login = $1", login).Scan(&user.ID, &user.Name, &user.Login, &user.Password, &user.Role)

	if err == pgx.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	err := r.db.QueryRow(ctx, "INSERT INTO users (name, login, password, role) VALUES ($1, $2, $3, $4) RETURNING id",
		user.Name, user.Login, user.Password, user.Role).Scan(&user.ID)

	return err
}

func (r *UserRepository) Update(ctx context.Context, id string, user *models.User) error {
	_, err := r.db.Exec(ctx, "UPDATE users SET name = $1, login = $2, password = $3, role = $4 WHERE id = $5",
		user.Name, user.Login, user.Password, user.Role, id)

	return err
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, "DELETE FROM users WHERE id = $1",
		id)

	return err
}
