package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// PostgresConversationRepository implements ConversationRepository using PostgreSQL via pgxpool.
type PostgresConversationRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresConversationRepository creates a new PostgresConversationRepository with the given connection pool.
func NewPostgresConversationRepository(pool *pgxpool.Pool) *PostgresConversationRepository {
	return &PostgresConversationRepository{pool: pool}
}

// Create persists a new conversation and returns it with server-generated fields populated.
func (r *PostgresConversationRepository) Create(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error) {
	now := time.Now().UTC()

	query := `INSERT INTO conversations (id, user_id, topic_id, status, proficiency_score, summary, started_at, ended_at, created_at, updated_at)
		VALUES (@id, @user_id, @topic_id, @status, @proficiency_score, @summary, @started_at, @ended_at, @created_at, @updated_at)
		RETURNING id, user_id, topic_id, status, proficiency_score, summary, started_at, ended_at, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":                conv.ID,
		"user_id":           conv.UserID,
		"topic_id":          conv.TopicID,
		"status":            string(conv.Status),
		"proficiency_score": conv.ProficiencyScore,
		"summary":           conv.Summary,
		"started_at":        now,
		"ended_at":          conv.EndedAt,
		"created_at":        now,
		"updated_at":        now,
	}

	row := r.pool.QueryRow(ctx, query, args)
	return scanConversation(row)
}

// GetByID retrieves a conversation by its unique identifier.
// Returns a domain.NotFoundError if the conversation does not exist.
func (r *PostgresConversationRepository) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	query := `SELECT id, user_id, topic_id, status, proficiency_score, summary, started_at, ended_at, created_at, updated_at
		FROM conversations WHERE id = @id`

	args := pgx.NamedArgs{"id": id}
	row := r.pool.QueryRow(ctx, query, args)

	conv, err := scanConversation(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "conversation", ID: id}
		}
		return nil, err
	}
	return conv, nil
}

// GetByIDWithMessages retrieves a conversation and all its messages ordered by sequence number.
// Returns a domain.NotFoundError if the conversation does not exist.
func (r *PostgresConversationRepository) GetByIDWithMessages(ctx context.Context, id string) (*domain.Conversation, []*domain.Message, error) {
	conv, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	msgQuery := `SELECT id, conversation_id, role, content, token_count, sequence_number, created_at
		FROM messages WHERE conversation_id = @conversation_id ORDER BY sequence_number ASC`

	args := pgx.NamedArgs{"conversation_id": id}
	rows, err := r.pool.Query(ctx, msgQuery, args)
	if err != nil {
		return nil, nil, fmt.Errorf("querying messages: %w", err)
	}
	defer rows.Close()

	var messages []*domain.Message
	for rows.Next() {
		var m domain.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.TokenCount, &m.SequenceNumber, &m.CreatedAt); err != nil {
			return nil, nil, fmt.Errorf("scanning message row: %w", err)
		}
		messages = append(messages, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterating message rows: %w", err)
	}

	if messages == nil {
		messages = []*domain.Message{}
	}

	return conv, messages, nil
}

// ListByUserID retrieves a paginated list of conversations for a user and the total count.
func (r *PostgresConversationRepository) ListByUserID(ctx context.Context, userID string, filter ConversationFilter) ([]*domain.Conversation, int, error) {
	args := pgx.NamedArgs{"user_id": userID}
	whereClause := "WHERE user_id = @user_id"

	if filter.Status != nil {
		whereClause += " AND status = @status"
		args["status"] = string(*filter.Status)
	}

	// Count query.
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM conversations %s", whereClause)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting conversations: %w", err)
	}

	// Data query.
	args["limit"] = filter.Limit
	args["offset"] = filter.Offset

	dataQuery := fmt.Sprintf(`SELECT id, user_id, topic_id, status, proficiency_score, summary, started_at, ended_at, created_at, updated_at
		FROM conversations %s ORDER BY created_at DESC LIMIT @limit OFFSET @offset`, whereClause)

	rows, err := r.pool.Query(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("listing conversations: %w", err)
	}
	defer rows.Close()

	var conversations []*domain.Conversation
	for rows.Next() {
		var c domain.Conversation
		if err := rows.Scan(&c.ID, &c.UserID, &c.TopicID, &c.Status, &c.ProficiencyScore,
			&c.Summary, &c.StartedAt, &c.EndedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scanning conversation row: %w", err)
		}
		conversations = append(conversations, &c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating conversation rows: %w", err)
	}

	if conversations == nil {
		conversations = []*domain.Conversation{}
	}

	return conversations, total, nil
}

// Update persists changes to an existing conversation.
// Returns a domain.NotFoundError if the conversation does not exist.
func (r *PostgresConversationRepository) Update(ctx context.Context, conv *domain.Conversation) (*domain.Conversation, error) {
	query := `UPDATE conversations SET
		status = @status, proficiency_score = @proficiency_score, summary = @summary, ended_at = @ended_at, updated_at = @updated_at
		WHERE id = @id
		RETURNING id, user_id, topic_id, status, proficiency_score, summary, started_at, ended_at, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":                conv.ID,
		"status":            string(conv.Status),
		"proficiency_score": conv.ProficiencyScore,
		"summary":           conv.Summary,
		"ended_at":          conv.EndedAt,
		"updated_at":        time.Now().UTC(),
	}

	row := r.pool.QueryRow(ctx, query, args)
	updated, err := scanConversation(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "conversation", ID: conv.ID}
		}
		return nil, err
	}
	return updated, nil
}

// AddMessage persists a new message in a conversation.
func (r *PostgresConversationRepository) AddMessage(ctx context.Context, msg *domain.Message) (*domain.Message, error) {
	query := `INSERT INTO messages (id, conversation_id, role, content, token_count, sequence_number, created_at)
		VALUES (@id, @conversation_id, @role, @content, @token_count, @sequence_number, @created_at)
		RETURNING id, conversation_id, role, content, token_count, sequence_number, created_at`

	args := pgx.NamedArgs{
		"id":              msg.ID,
		"conversation_id": msg.ConversationID,
		"role":            string(msg.Role),
		"content":         msg.Content,
		"token_count":     msg.TokenCount,
		"sequence_number": msg.SequenceNumber,
		"created_at":      time.Now().UTC(),
	}

	row := r.pool.QueryRow(ctx, query, args)

	var m domain.Message
	err := row.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.TokenCount, &m.SequenceNumber, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("adding message: %w", err)
	}

	return &m, nil
}

// GetNextSequenceNumber returns the next available sequence number for a conversation.
func (r *PostgresConversationRepository) GetNextSequenceNumber(ctx context.Context, conversationID string) (int, error) {
	query := `SELECT COALESCE(MAX(sequence_number), 0) + 1 FROM messages WHERE conversation_id = @conversation_id`

	args := pgx.NamedArgs{"conversation_id": conversationID}
	var nextSeq int
	if err := r.pool.QueryRow(ctx, query, args).Scan(&nextSeq); err != nil {
		return 0, fmt.Errorf("getting next sequence number: %w", err)
	}

	return nextSeq, nil
}

// scanConversation scans a single conversation row into a domain.Conversation.
func scanConversation(row pgx.Row) (*domain.Conversation, error) {
	var c domain.Conversation
	err := row.Scan(&c.ID, &c.UserID, &c.TopicID, &c.Status, &c.ProficiencyScore,
		&c.Summary, &c.StartedAt, &c.EndedAt, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("scanning conversation: %w", err)
	}
	return &c, nil
}
