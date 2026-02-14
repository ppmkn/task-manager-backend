package repository

import (
	"context"

	"github.com/ppmkn/task-manager-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TokenRepository struct {
	db *pgxpool.Pool
}

func NewTokenRepository(db *pgxpool.Pool) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	err := r.db.QueryRow(ctx, "INSERT INTO refresh_tokens (user_id, token, expires_at, created_at, ip, user_agent) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at",
		token.UserID, token.Token, token.ExpiresAt, token.CreatedAt, token.IP, token.UserAgent).Scan(&token.ID, &token.CreatedAt)

	return err
}

func (r *TokenRepository) GetByToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var t models.RefreshToken

	err := r.db.QueryRow(ctx, "SELECT id, user_id, token, expires_at, created_at, ip, user_agent FROM refresh_tokens WHERE token = $1", token).Scan(&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.CreatedAt, &t.IP, &t.UserAgent)

	if err == pgx.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *TokenRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, "DELETE FROM refresh_tokens WHERE id = $1",
		id)

	return err
}

func (r *TokenRepository) DeleteAllByUserID(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1",
		userID)

	return err
}
