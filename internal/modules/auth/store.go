package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")
var ErrAlreadyExists = errors.New("already exists")

type User struct {
	ID                 int
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
	Name               string
	Email              string
	Password           string
	GoogleID           *string
	AvatarURL          *string
	Provider           string
	IsSubscriber       bool
	SubscriptionStatus *string
	Role               string
}

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) *Store {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		panic(fmt.Errorf("open sqlite: %w", err))
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &Store{db: db}
}

func (s *Store) FindByEmail(ctx context.Context, email string) (*User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, created_at, updated_at, deleted_at, name, email, password, google_id, avatar_url, provider, is_subscriber, subscription_status
		FROM users
		WHERE deleted_at IS NULL AND lower(email) = lower(?)
		LIMIT 1
	`, email)

	return scanUser(row)
}

func (s *Store) FindByID(ctx context.Context, id int) (*User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, created_at, updated_at, deleted_at, name, email, password, google_id, avatar_url, provider, is_subscriber, subscription_status
		FROM users
		WHERE deleted_at IS NULL AND id = ?
		LIMIT 1
	`, id)

	return scanUser(row)
}

func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string) (*User, error) {
	now := time.Now().UTC()

	result, err := s.db.ExecContext(ctx, `
		INSERT INTO users (created_at, updated_at, name, email, password, provider, is_subscriber)
		SELECT ?, ?, ?, ?, ?, 'local', 0
		WHERE NOT EXISTS (
			SELECT 1 FROM users WHERE deleted_at IS NULL AND lower(email) = lower(?)
		)
	`, now, now, name, email, passwordHash, email)

	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("create user rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return nil, ErrAlreadyExists
	}

	return s.FindByEmail(ctx, email)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (*User, error) {
	var user User
	var createdAt, updatedAt sql.NullTime
	var deletedAt sql.NullTime
	var googleID, avatarURL, provider, subscriptionStatus sql.NullString
	var isSubscriber sql.NullBool

	err := row.Scan(
		&user.ID,
		&createdAt,
		&updatedAt,
		&deletedAt,
		&user.Name,
		&user.Email,
		&user.Password,
		&googleID,
		&avatarURL,
		&provider,
		&isSubscriber,
		&subscriptionStatus,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("scan user: %w", err)
	}

	if createdAt.Valid {
		user.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		user.UpdatedAt = updatedAt.Time
	}
	if deletedAt.Valid {
		user.DeletedAt = &deletedAt.Time
	}
	if googleID.Valid {
		user.GoogleID = &googleID.String
	}
	if avatarURL.Valid {
		user.AvatarURL = &avatarURL.String
	}
	if provider.Valid {
		user.Provider = provider.String
	} else {
		user.Provider = "local"
	}
	if isSubscriber.Valid {
		user.IsSubscriber = isSubscriber.Bool
	}
	if subscriptionStatus.Valid {
		user.SubscriptionStatus = &subscriptionStatus.String
	}

	return &user, nil
}
