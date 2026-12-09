package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PassportGo/PassportGo/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: conectar: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}

	if err := migratePostgres(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: migrate: %w", err)
	}

	return &PostgresStore{pool: pool}, nil
}

func migratePostgres(ctx context.Context, pool *pgxpool.Pool) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id            BIGSERIAL PRIMARY KEY,
		name          TEXT NOT NULL,
		email         TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		provider      TEXT NOT NULL DEFAULT 'local',
		provider_id   TEXT,
		created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
	);
	CREATE INDEX IF NOT EXISTS idx_users_provider_id
		ON users(provider, provider_id);
	`
	_, err := pool.Exec(ctx, schema)
	return err
}

func (s *PostgresStore) Save(ctx context.Context, u models.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key := normalizeEmail(u.Email)
	if key == "" {
		return errors.New("email vazio")
	}

	_, err := s.pool.Exec(ctx,
		`INSERT INTO users (name, email, password_hash, provider, provider_id)
		 VALUES ($1, $2, $3, $4, $5)`,
		u.Name, key, u.PasswordHash, defaultProvider(u.Provider), u.ProviderID,
	)
	if err != nil {
		if isPostgresUniqueViolation(err) {
			return ErrEmailExists
		}
		return err
	}
	return nil
}

func (s *PostgresStore) FindByEmail(ctx context.Context, email string) (models.User, error) {
	if err := ctx.Err(); err != nil {
		return models.User{}, err
	}
	key := normalizeEmail(email)

	var u models.User
	var providerID *string
	err := s.pool.QueryRow(ctx,
		`SELECT name, email, password_hash, provider, provider_id
		 FROM users WHERE email = $1`, key,
	).Scan(&u.Name, &u.Email, &u.PasswordHash, &u.Provider, &providerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, err
	}
	if providerID != nil {
		u.ProviderID = *providerID
	}
	return u, nil
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *PostgresStore) Close() error {
	s.pool.Close()
	return nil
}

// isPostgresUniqueViolation detecta UNIQUE constraint pelo código SQLSTATE
// (23505). Não depende da mensagem do erro.
func isPostgresUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
