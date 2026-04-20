package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// PostgresCorrectionRepository implements CorrectionRepository using PostgreSQL via pgxpool.
type PostgresCorrectionRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresCorrectionRepository creates a new PostgresCorrectionRepository with the given connection pool.
func NewPostgresCorrectionRepository(pool *pgxpool.Pool) *PostgresCorrectionRepository {
	return &PostgresCorrectionRepository{pool: pool}
}

// Create persists a new correction and returns it with server-generated fields populated.
func (r *PostgresCorrectionRepository) Create(ctx context.Context, correction *domain.Correction) (*domain.Correction, error) {
	now := time.Now().UTC()

	query := `INSERT INTO corrections (id, message_id, conversation_id, user_id, original_text, corrected_text,
		explanation_de, explanation_en, severity, grammar_category, created_at)
		VALUES (@id, @message_id, @conversation_id, @user_id, @original_text, @corrected_text,
			@explanation_de, @explanation_en, @severity, @grammar_category, @created_at)
		RETURNING id, message_id, conversation_id, user_id, original_text, corrected_text,
			explanation_de, explanation_en, severity, grammar_category, created_at`

	var grammarCat *string
	if correction.GrammarCategory != nil {
		s := string(*correction.GrammarCategory)
		grammarCat = &s
	}

	args := pgx.NamedArgs{
		"id":               correction.ID,
		"message_id":       correction.MessageID,
		"conversation_id":  correction.ConversationID,
		"user_id":          correction.UserID,
		"original_text":    correction.OriginalText,
		"corrected_text":   correction.CorrectedText,
		"explanation_de":   correction.ExplanationDE,
		"explanation_en":   correction.ExplanationEN,
		"severity":         string(correction.Severity),
		"grammar_category": grammarCat,
		"created_at":       now,
	}

	row := r.pool.QueryRow(ctx, query, args)
	return scanCorrection(row)
}

// ListByConversationID retrieves all corrections for the given conversation ordered by creation time.
func (r *PostgresCorrectionRepository) ListByConversationID(ctx context.Context, conversationID string) ([]*domain.Correction, error) {
	query := `SELECT id, message_id, conversation_id, user_id, original_text, corrected_text,
		explanation_de, explanation_en, severity, grammar_category, created_at
		FROM corrections WHERE conversation_id = @conversation_id ORDER BY created_at ASC`

	args := pgx.NamedArgs{"conversation_id": conversationID}
	rows, err := r.pool.Query(ctx, query, args)
	if err != nil {
		return nil, fmt.Errorf("listing corrections: %w", err)
	}
	defer rows.Close()

	var corrections []*domain.Correction
	for rows.Next() {
		var c domain.Correction
		var grammarCat *string
		if err := rows.Scan(&c.ID, &c.MessageID, &c.ConversationID, &c.UserID,
			&c.OriginalText, &c.CorrectedText, &c.ExplanationDE, &c.ExplanationEN,
			&c.Severity, &grammarCat, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning correction row: %w", err)
		}
		if grammarCat != nil {
			gc := domain.GrammarCategory(*grammarCat)
			c.GrammarCategory = &gc
		}
		corrections = append(corrections, &c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating correction rows: %w", err)
	}

	if corrections == nil {
		corrections = []*domain.Correction{}
	}

	return corrections, nil
}

// scanCorrection scans a single correction row into a domain.Correction.
func scanCorrection(row pgx.Row) (*domain.Correction, error) {
	var c domain.Correction
	var grammarCat *string
	err := row.Scan(&c.ID, &c.MessageID, &c.ConversationID, &c.UserID,
		&c.OriginalText, &c.CorrectedText, &c.ExplanationDE, &c.ExplanationEN,
		&c.Severity, &grammarCat, &c.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("scanning correction: %w", err)
	}
	if grammarCat != nil {
		gc := domain.GrammarCategory(*grammarCat)
		c.GrammarCategory = &gc
	}
	return &c, nil
}
