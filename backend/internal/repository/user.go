package repository

import (
	"context"
	"errors"
	"meetplanner/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)
type UserRepository struct { db *pgxpool.Pool }
func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db} }
func (r *UserRepository) Create(ctx context.Context, email, name, hash string) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRow(ctx, `INSERT INTO users(email,display_name,password_hash) VALUES($1,$2,$3) RETURNING id,email,display_name,created_at`, email,name,hash).Scan(&u.ID,&u.Email,&u.DisplayName,&u.CreatedAt)
	return u, err
}
func (r *UserRepository) ByEmail(ctx context.Context, email string) (domain.User,string,error) {
	var u domain.User; var hash string
	err := r.db.QueryRow(ctx, `SELECT id,email,display_name,password_hash,created_at FROM users WHERE email=$1`,email).Scan(&u.ID,&u.Email,&u.DisplayName,&hash,&u.CreatedAt)
	if errors.Is(err,pgx.ErrNoRows) { return u,"",domain.ErrNotFound }
	return u,hash,err
}
func (r *UserRepository) ByID(ctx context.Context,id string) (domain.User,error) {
	var u domain.User
	err:=r.db.QueryRow(ctx,`SELECT id,email,display_name,created_at FROM users WHERE id=$1`,id).Scan(&u.ID,&u.Email,&u.DisplayName,&u.CreatedAt)
	if errors.Is(err,pgx.ErrNoRows) { return u,domain.ErrNotFound }; return u,err
}
