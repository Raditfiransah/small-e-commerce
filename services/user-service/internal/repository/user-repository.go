package repository

import (
	"context"
	"github.com/Raditfiransah/orderflow/user-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

const userColumns = `id::text, email, name, role, created_at`

type UserRepository struct{ db *pgxpool.Pool }

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(ctx context.Context, user model.User, passwordHash string) (model.User, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO users (email, name, password_hash, role) VALUES ($1,$2,$3,$4) RETURNING `+userColumns,
		user.Email, user.Name, passwordHash, user.Role).Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) Get(ctx context.Context, id string) (model.User, error) {
	var user model.User
	err := r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id).Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) CredentialsByEmail(ctx context.Context, email string) (model.Credentials, error) {
	var credentials model.Credentials
	err := r.db.QueryRow(ctx, `SELECT id::text, email, password_hash, role FROM users WHERE email = $1`, email).
		Scan(&credentials.ID, &credentials.Email, &credentials.PasswordHash, &credentials.Role)
	return credentials, err
}

func (r *UserRepository) CredentialsByID(ctx context.Context, id string) (model.Credentials, error) {
	var credentials model.Credentials
	err := r.db.QueryRow(ctx, `SELECT id::text, email, password_hash, role FROM users WHERE id = $1`, id).
		Scan(&credentials.ID, &credentials.Email, &credentials.PasswordHash, &credentials.Role)
	return credentials, err
}
