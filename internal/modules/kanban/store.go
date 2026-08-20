package kanban

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrStageNotFound = errors.New("stage not found")
)

type Stage struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Position int    `json:"position"`
}

type Funnel struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Color    string  `json:"color"`
	Position int     `json:"position,omitempty"`
	Stages   []Stage `json:"stages"`
}

type ConversationStage struct {
	StageID    int    `json:"stageId"`
	StageName  string `json:"stageName"`
	StageColor string `json:"stageColor"`
	FunnelID   int    `json:"funnelId"`
	FunnelName string `json:"funnelName"`
}

// ScheduledMessage.Attachments é uma string JSON, ex.:
//
//	[{"originalName":"foto.png","path":"...","mimeType":"image/png","size":123}]
//
// O widget do Chatwoot faz JSON.parse(msg.attachments) e lê attachments[0].originalName.
type ScheduledMessage struct {
	ID             int       `json:"id"`
	ConversationID int       `json:"conversationId"`
	Message        string    `json:"message"`
	ScheduledAt    time.Time `json:"scheduledAt"`
	Attachments    string    `json:"attachments"`
	Status         string    `json:"status"`
}

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	if err := s.seed(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS kanban_funnels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			color TEXT NOT NULL DEFAULT '#3b82f6',
			position INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS kanban_stages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			funnel_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			color TEXT NOT NULL DEFAULT '#9ca3af',
			position INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS kanban_conversation_stages (
			conversation_id INTEGER PRIMARY KEY,
			stage_id INTEGER NOT NULL,
			funnel_id INTEGER NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS kanban_scheduled_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			conversation_id INTEGER NOT NULL,
			message TEXT NOT NULL DEFAULT '',
			scheduled_at DATETIME NOT NULL,
			attachments TEXT NOT NULL DEFAULT '[]',
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
	}

	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate kanban: %w", err)
		}
	}
	return nil
}

func (s *Store) seed() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM kanban_funnels`).Scan(&count); err != nil {
		return fmt.Errorf("count funnels: %w", err)
	}
	if count > 0 {
		return nil
	}

	funnelID, err := s.createFunnel(context.Background(), "Vendas", "#3b82f6", 0)
	if err != nil {
		return err
	}

	stages := []struct {
		name  string
		color string
	}{
		{"Novo Lead", "#9ca3af"},
		{"Em Atendimento", "#f59e0b"},
		{"Negociação", "#8b5cf6"},
		{"Fechado", "#10b981"},
		{"Perdido", "#ef4444"},
	}
	for i, st := range stages {
		if err := s.createStage(context.Background(), funnelID, st.name, st.color, i); err != nil {
			return err
		}
	}
	return nil
}

// ── Funnels / Stages ──────────────────────────────────────────────────────

func (s *Store) ListFunnels(ctx context.Context) ([]Funnel, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, color, position FROM kanban_funnels ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query funnels: %w", err)
	}
	defer rows.Close()

	funnels := make([]Funnel, 0)
	for rows.Next() {
		var f Funnel
		if err := rows.Scan(&f.ID, &f.Name, &f.Color, &f.Position); err != nil {
			return nil, fmt.Errorf("scan funnel: %w", err)
		}
		f.Stages = []Stage{}
		funnels = append(funnels, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate funnels: %w", err)
	}

	for i := range funnels {
		stages, err := s.listStages(ctx, funnels[i].ID)
		if err != nil {
			return nil, err
		}
		funnels[i].Stages = stages
	}

	return funnels, nil
}

func (s *Store) listStages(ctx context.Context, funnelID int) ([]Stage, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, color, position FROM kanban_stages WHERE funnel_id = ? ORDER BY position ASC, id ASC
	`, funnelID)
	if err != nil {
		return nil, fmt.Errorf("query stages: %w", err)
	}
	defer rows.Close()

	stages := make([]Stage, 0)
	for rows.Next() {
		var st Stage
		if err := rows.Scan(&st.ID, &st.Name, &st.Color, &st.Position); err != nil {
			return nil, fmt.Errorf("scan stage: %w", err)
		}
		stages = append(stages, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stages: %w", err)
	}
	return stages, nil
}

func (s *Store) createFunnel(ctx context.Context, name, color string, position int) (int, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO kanban_funnels (name, color, position, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`, name, color, position, now, now)
	if err != nil {
		return 0, fmt.Errorf("create funnel: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create funnel id: %w", err)
	}
	return int(id), nil
}

func (s *Store) createStage(ctx context.Context, funnelID int, name, color string, position int) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO kanban_stages (funnel_id, name, color, position, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, funnelID, name, color, position, now, now)
	if err != nil {
		return fmt.Errorf("create stage: %w", err)
	}
	return nil
}

// ── Conversation ↔ Stage ──────────────────────────────────────────────────

func (s *Store) GetConversationStage(ctx context.Context, conversationID int) (*ConversationStage, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT
			kcs.stage_id,
			kcs.funnel_id,
			st.name,
			st.color,
			f.name
		FROM kanban_conversation_stages kcs
		JOIN kanban_stages st ON st.id = kcs.stage_id
		JOIN kanban_funnels f ON f.id = kcs.funnel_id
		WHERE kcs.conversation_id = ?
	`, conversationID)

	var cs ConversationStage
	if err := row.Scan(&cs.StageID, &cs.FunnelID, &cs.StageName, &cs.StageColor, &cs.FunnelName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get conversation stage: %w", err)
	}
	return &cs, nil
}

func (s *Store) SetConversationStage(ctx context.Context, conversationID, stageID int) (*ConversationStage, error) {
	var funnelID int
	err := s.db.QueryRowContext(ctx, `SELECT funnel_id FROM kanban_stages WHERE id = ?`, stageID).Scan(&funnelID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("resolve stage: %w", err)
	}

	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO kanban_conversation_stages (conversation_id, stage_id, funnel_id, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(conversation_id) DO UPDATE SET
			stage_id = excluded.stage_id,
			funnel_id = excluded.funnel_id,
			updated_at = excluded.updated_at
	`, conversationID, stageID, funnelID, now); err != nil {
		return nil, fmt.Errorf("set conversation stage: %w", err)
	}

	return s.GetConversationStage(ctx, conversationID)
}

func (s *Store) RemoveConversationStage(ctx context.Context, conversationID int) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM kanban_conversation_stages WHERE conversation_id = ?`, conversationID); err != nil {
		return fmt.Errorf("remove conversation stage: %w", err)
	}
	return nil
}

// ── Scheduled Messages ────────────────────────────────────────────────────

func (s *Store) ListScheduledMessages(ctx context.Context, conversationID int) ([]ScheduledMessage, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, conversation_id, message, scheduled_at, attachments, status
		FROM kanban_scheduled_messages
		WHERE conversation_id = ?
		ORDER BY scheduled_at ASC, id ASC
	`, conversationID)
	if err != nil {
		return nil, fmt.Errorf("query scheduled messages: %w", err)
	}
	defer rows.Close()

	messages := make([]ScheduledMessage, 0)
	for rows.Next() {
		m, err := scanScheduledMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate scheduled messages: %w", err)
	}
	return messages, nil
}

func (s *Store) FindScheduledMessage(ctx context.Context, id, conversationID int) (ScheduledMessage, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, conversation_id, message, scheduled_at, attachments, status
		FROM kanban_scheduled_messages
		WHERE id = ? AND conversation_id = ?
	`, id, conversationID)
	return scanScheduledMessage(row)
}

func (s *Store) CreateScheduledMessage(ctx context.Context, conversationID int, message string, scheduledAt time.Time, attachments string) (ScheduledMessage, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO kanban_scheduled_messages (conversation_id, message, scheduled_at, attachments, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', ?, ?)
	`, conversationID, message, scheduledAt.UTC().Format(time.RFC3339), attachments, now, now)
	if err != nil {
		return ScheduledMessage{}, fmt.Errorf("create scheduled message: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return ScheduledMessage{}, fmt.Errorf("create scheduled message id: %w", err)
	}
	return s.FindScheduledMessage(ctx, int(id), conversationID)
}

func (s *Store) UpdateScheduledMessage(ctx context.Context, id, conversationID int, message string, scheduledAt time.Time, attachments string) (ScheduledMessage, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
		UPDATE kanban_scheduled_messages
		SET message = ?, scheduled_at = ?, attachments = ?, updated_at = ?
		WHERE id = ? AND conversation_id = ?
	`, message, scheduledAt.UTC().Format(time.RFC3339), attachments, now, id, conversationID)
	if err != nil {
		return ScheduledMessage{}, fmt.Errorf("update scheduled message: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ScheduledMessage{}, fmt.Errorf("update scheduled message rows: %w", err)
	}
	if affected == 0 {
		return ScheduledMessage{}, ErrNotFound
	}
	return s.FindScheduledMessage(ctx, id, conversationID)
}

func (s *Store) CancelScheduledMessage(ctx context.Context, id, conversationID int) error {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
		UPDATE kanban_scheduled_messages SET status = 'cancelled', updated_at = ?
		WHERE id = ? AND conversation_id = ?
	`, now, id, conversationID)
	if err != nil {
		return fmt.Errorf("cancel scheduled message: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("cancel scheduled message rows: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ── Dispatcher (envio agendado) ─────────────────────────────────────────

func (s *Store) ListDuePendingMessages(ctx context.Context, now time.Time) ([]ScheduledMessage, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, conversation_id, message, scheduled_at, attachments, status
		FROM kanban_scheduled_messages
		WHERE status = 'pending' AND scheduled_at <= ?
		ORDER BY scheduled_at ASC, id ASC
	`, now.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, fmt.Errorf("query due messages: %w", err)
	}
	defer rows.Close()

	messages := make([]ScheduledMessage, 0)
	for rows.Next() {
		m, err := scanScheduledMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due messages: %w", err)
	}
	return messages, nil
}

func (s *Store) MarkSent(ctx context.Context, id int) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE kanban_scheduled_messages SET status = 'sent', updated_at = ? WHERE id = ?`, time.Now().UTC(), id); err != nil {
		return fmt.Errorf("mark message sent: %w", err)
	}
	return nil
}

func (s *Store) MarkFailed(ctx context.Context, id int) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE kanban_scheduled_messages SET status = 'failed', updated_at = ? WHERE id = ?`, time.Now().UTC(), id); err != nil {
		return fmt.Errorf("mark message failed: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanScheduledMessage(row scanner) (ScheduledMessage, error) {
	var (
		m           ScheduledMessage
		scheduledAt string
	)
	if err := row.Scan(&m.ID, &m.ConversationID, &m.Message, &scheduledAt, &m.Attachments, &m.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ScheduledMessage{}, ErrNotFound
		}
		return ScheduledMessage{}, fmt.Errorf("scan scheduled message: %w", err)
	}
	if t, err := time.Parse(time.RFC3339, scheduledAt); err == nil {
		m.ScheduledAt = t
	}
	return m, nil
}
