package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"api-iau2/internal/modules/instance"
)

type InstanceStore struct {
	db *sql.DB
}

func NewInstanceStore(dsn string) (*InstanceStore, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	return &InstanceStore{db: db}, nil
}

func (s *InstanceStore) List(ctx context.Context) ([]instance.Record, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			id,
			name,
			status,
			phone_number,
			profile_name,
			profile_pic,
			updated_at,
			webhook_url,
			webhook_token,
			s_ip_host,
			s_ip_user,
			s_ip_password,
			s_ip_destination
		FROM instances
		WHERE deleted_at IS NULL
		ORDER BY created_at ASC, name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query instances: %w", err)
	}
	defer rows.Close()

	var results []instance.Record
	for rows.Next() {
		item, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan instance: %w", err)
		}
		results = append(results, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate instances: %w", err)
	}

	return results, nil
}

func (s *InstanceStore) Create(ctx context.Context, name string) (instance.Record, error) {
	now := time.Now().UTC()
	id := uuid.NewString()

	result, err := s.db.ExecContext(ctx, `
		INSERT INTO instances (
			id, created_at, updated_at, deleted_at, name, status, phone_number, profile_name, profile_pic,
			webhook_url, webhook_token, s_ip_connection_id, s_ip_host, s_ip_user, s_ip_password, s_ip_destination, last_seen
		)
		SELECT ?, ?, ?, NULL, ?, 'disconnected', '', '', '', '', '', '', '', '', '', '', NULL
		WHERE NOT EXISTS (
			SELECT 1 FROM instances WHERE deleted_at IS NULL AND lower(name) = lower(?)
		)
	`, id, now, now, name, name)
	if err != nil {
		return instance.Record{}, fmt.Errorf("create instance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return instance.Record{}, fmt.Errorf("create instance rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return instance.Record{}, instance.ErrAlreadyExists
	}

	return s.FindByName(ctx, name)
}

func (s *InstanceStore) UpdateStatusByName(ctx context.Context, name, status string) (instance.Record, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET status = ?, updated_at = ?
		WHERE deleted_at IS NULL AND lower(name) = lower(?)
	`, status, time.Now().UTC(), name)
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance status rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return instance.Record{}, instance.ErrNotFound
	}

	return s.FindByName(ctx, name)
}

func (s *InstanceStore) UpdateInfoByName(ctx context.Context, name, status, phoneNumber, profileName, profilePic string) (instance.Record, error) {
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET 
			status = CASE WHEN ? != '' THEN ? ELSE status END,
			phone_number = CASE WHEN ? != '' THEN ? ELSE phone_number END,
			profile_name = CASE WHEN ? != '' THEN ? ELSE profile_name END,
			profile_pic = CASE WHEN ? != '' THEN ? ELSE profile_pic END,
			updated_at = ?
		WHERE deleted_at IS NULL AND lower(name) = lower(?)
	`, status, status, phoneNumber, phoneNumber, profileName, profileName, profilePic, profilePic, now, name)
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance info: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance info rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return instance.Record{}, instance.ErrNotFound
	}

	return s.FindByName(ctx, name)
}


func (s *InstanceStore) DeleteByName(ctx context.Context, name string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET deleted_at = ?, updated_at = ?
		WHERE deleted_at IS NULL AND lower(name) = lower(?)
	`, time.Now().UTC(), time.Now().UTC(), name)
	if err != nil {
		return fmt.Errorf("delete instance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete instance rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return instance.ErrNotFound
	}

	return nil
}

func (s *InstanceStore) FindByName(ctx context.Context, name string) (instance.Record, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT
			id,
			name,
			status,
			phone_number,
			profile_name,
			profile_pic,
			updated_at,
			webhook_url,
			webhook_token,
			s_ip_host,
			s_ip_user,
			s_ip_password,
			s_ip_destination
		FROM instances
		WHERE deleted_at IS NULL AND lower(name) = lower(?)
		LIMIT 1
	`, name)

	item, err := scanRecord(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return instance.Record{}, instance.ErrNotFound
		}
		return instance.Record{}, err
	}

	return item, nil
}

func (s *InstanceStore) Upsert(ctx context.Context, item instance.Record) (instance.Record, error) {
	existing, err := s.FindByName(ctx, item.InstanceName)
	if err != nil && !errors.Is(err, instance.ErrNotFound) {
		return instance.Record{}, err
	}

	now := time.Now().UTC()
	if errors.Is(err, instance.ErrNotFound) {
		return s.upsertNew(ctx, item, now)
	}

	return s.upsertExisting(ctx, existing.InstanceID, item, now)
}

func (s *InstanceStore) upsertNew(ctx context.Context, item instance.Record, now time.Time) (instance.Record, error) {
	if item.InstanceID == "" {
		item.InstanceID = uuid.NewString()
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO instances (
			id, created_at, updated_at, deleted_at, name, status, phone_number, profile_name, profile_pic,
			webhook_url, webhook_token, s_ip_connection_id, s_ip_host, s_ip_user, s_ip_password, s_ip_destination, last_seen
		) VALUES (?, ?, ?, NULL, ?, ?, ?, ?, ?, '', '', '', '', '', '', '', NULL)
	`, item.InstanceID, now, now, item.InstanceName, statusOrDefault(item.Status), item.Owner, item.ProfileName, item.ProfilePicURL)
	if err != nil {
		return instance.Record{}, fmt.Errorf("insert upsert instance: %w", err)
	}

	return s.FindByName(ctx, item.InstanceName)
}

func (s *InstanceStore) upsertExisting(ctx context.Context, idToUse string, item instance.Record, now time.Time) (instance.Record, error) {
	if item.InstanceID != "" {
		idToUse = item.InstanceID
	}

	_, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET id = ?, updated_at = ?, deleted_at = NULL, status = ?, phone_number = ?, profile_name = ?, profile_pic = ?
		WHERE lower(name) = lower(?)
	`, idToUse, now, statusOrDefault(item.Status), item.Owner, item.ProfileName, item.ProfilePicURL, item.InstanceName)
	if err != nil {
		return instance.Record{}, fmt.Errorf("update upsert instance: %w", err)
	}

	return s.FindByName(ctx, item.InstanceName)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRecord(row scanner) (instance.Record, error) {
	var (
		item       instance.Record
		status     sql.NullString
		owner      sql.NullString
		profile    sql.NullString
		profilePic sql.NullString
		updatedAt  sql.NullTime
		webhookURL sql.NullString
		webhookTok sql.NullString
		sipHost    sql.NullString
		sipUser    sql.NullString
		sipPass    sql.NullString
		sipDest    sql.NullString
	)

	if err := row.Scan(
		&item.InstanceID,
		&item.InstanceName,
		&status,
		&owner,
		&profile,
		&profilePic,
		&updatedAt,
		&webhookURL,
		&webhookTok,
		&sipHost,
		&sipUser,
		&sipPass,
		&sipDest,
	); err != nil {
		return instance.Record{}, fmt.Errorf("scan instance: %w", err)
	}

	item.Status = statusOrDefault(status.String)
	item.Owner = owner.String
	item.ProfileName = profile.String
	item.ProfilePicURL = profilePic.String
	item.Integration = "WHATSAPP-BAILEYS"
	if updatedAt.Valid {
		value := updatedAt.Time.UTC()
		item.UpdatedAt = &value
	}
	item.WebhookURL = webhookURL.String
	item.WebhookToken = webhookTok.String
	item.SIPHost = sipHost.String
	item.SIPUser = sipUser.String
	item.SIPPassword = sipPass.String
	item.SIPDestination = sipDest.String

	return item, nil
}

func (s *InstanceStore) FindByID(ctx context.Context, id string) (instance.Record, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT
			id,
			name,
			status,
			phone_number,
			profile_name,
			profile_pic,
			updated_at,
			webhook_url,
			webhook_token,
			s_ip_host,
			s_ip_user,
			s_ip_password,
			s_ip_destination
		FROM instances
		WHERE deleted_at IS NULL AND id = ?
		LIMIT 1
	`, id)

	item, err := scanRecord(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return instance.Record{}, instance.ErrNotFound
		}
		return instance.Record{}, err
	}

	return item, nil
}

func (s *InstanceStore) UpdateSIP(ctx context.Context, id, host, username, password, destination string) (instance.Record, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET s_ip_host = ?, s_ip_user = ?, s_ip_password = ?, s_ip_destination = ?, updated_at = ?
		WHERE deleted_at IS NULL AND id = ?
	`, host, username, password, destination, time.Now().UTC(), id)
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance sip: %w", err)
	}

	return s.FindByID(ctx, id)
}

func (s *InstanceStore) UpdateWebhook(ctx context.Context, id, webhookURL, webhookToken, destination string) (instance.Record, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE instances
		SET webhook_url = ?, webhook_token = ?, s_ip_destination = ?, updated_at = ?
		WHERE deleted_at IS NULL AND id = ?
	`, webhookURL, webhookToken, destination, time.Now().UTC(), id)
	if err != nil {
		return instance.Record{}, fmt.Errorf("update instance webhook: %w", err)
	}

	return s.FindByID(ctx, id)
}

func statusOrDefault(value string) string {
	if value == "" {
		return "disconnected"
	}

	return value
}
