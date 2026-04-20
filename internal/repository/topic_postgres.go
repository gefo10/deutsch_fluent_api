package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// PostgresTopicRepository implements TopicRepository using PostgreSQL via pgxpool.
type PostgresTopicRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresTopicRepository creates a new PostgresTopicRepository with the given connection pool.
func NewPostgresTopicRepository(pool *pgxpool.Pool) *PostgresTopicRepository {
	return &PostgresTopicRepository{pool: pool}
}

// List retrieves a paginated, filtered list of topics and the total matching count.
func (r *PostgresTopicRepository) List(ctx context.Context, filter TopicFilter) ([]*domain.Topic, int, error) {
	var conditions []string
	args := pgx.NamedArgs{}

	if filter.Category != nil {
		conditions = append(conditions, "category = @category")
		args["category"] = string(*filter.Category)
	}
	if filter.Difficulty != nil {
		conditions = append(conditions, "difficulty = @difficulty")
		args["difficulty"] = string(*filter.Difficulty)
	}
	if filter.IsActive != nil {
		conditions = append(conditions, "is_active = @is_active")
		args["is_active"] = *filter.IsActive
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count query.
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM topics %s", whereClause)
	var total int
	if err := r.pool.QueryRow(ctx, countQuery, args).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting topics: %w", err)
	}

	// Data query.
	args["limit"] = filter.Limit
	args["offset"] = filter.Offset

	dataQuery := fmt.Sprintf(`SELECT id, title, description, category, difficulty, example_prompts,
		is_active, created_at, updated_at
		FROM topics %s ORDER BY created_at DESC LIMIT @limit OFFSET @offset`, whereClause)

	rows, err := r.pool.Query(ctx, dataQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("listing topics: %w", err)
	}
	defer rows.Close()

	var topics []*domain.Topic
	for rows.Next() {
		var t domain.Topic
		var promptsJSON []byte
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Category, &t.Difficulty,
			&promptsJSON, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scanning topic row: %w", err)
		}
		if promptsJSON != nil {
			if err := json.Unmarshal(promptsJSON, &t.ExamplePrompts); err != nil {
				return nil, 0, fmt.Errorf("unmarshaling example_prompts: %w", err)
			}
		}
		if t.ExamplePrompts == nil {
			t.ExamplePrompts = []string{}
		}
		topics = append(topics, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating topic rows: %w", err)
	}

	if topics == nil {
		topics = []*domain.Topic{}
	}

	return topics, total, nil
}

// GetByID retrieves a topic by its unique identifier.
// Returns a domain.NotFoundError if the topic does not exist.
func (r *PostgresTopicRepository) GetByID(ctx context.Context, id string) (*domain.Topic, error) {
	query := `SELECT id, title, description, category, difficulty, example_prompts,
		is_active, created_at, updated_at
		FROM topics WHERE id = @id`

	args := pgx.NamedArgs{"id": id}
	row := r.pool.QueryRow(ctx, query, args)

	var t domain.Topic
	var promptsJSON []byte
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Category, &t.Difficulty,
		&promptsJSON, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "topic", ID: id}
		}
		return nil, fmt.Errorf("querying topic by id: %w", err)
	}

	if promptsJSON != nil {
		if err := json.Unmarshal(promptsJSON, &t.ExamplePrompts); err != nil {
			return nil, fmt.Errorf("unmarshaling example_prompts: %w", err)
		}
	}
	if t.ExamplePrompts == nil {
		t.ExamplePrompts = []string{}
	}

	return &t, nil
}

// Create persists a new topic and returns it with server-generated fields populated.
func (r *PostgresTopicRepository) Create(ctx context.Context, topic *domain.Topic) (*domain.Topic, error) {
	promptsJSON, err := json.Marshal(topic.ExamplePrompts)
	if err != nil {
		return nil, fmt.Errorf("marshaling example_prompts: %w", err)
	}

	now := time.Now().UTC()
	query := `INSERT INTO topics (id, title, description, category, difficulty, example_prompts,
		is_active, created_at, updated_at)
		VALUES (@id, @title, @description, @category, @difficulty, @example_prompts,
			@is_active, @created_at, @updated_at)
		RETURNING id, title, description, category, difficulty, example_prompts,
			is_active, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":              topic.ID,
		"title":           topic.Title,
		"description":     topic.Description,
		"category":        string(topic.Category),
		"difficulty":      string(topic.Difficulty),
		"example_prompts": promptsJSON,
		"is_active":       topic.IsActive,
		"created_at":      now,
		"updated_at":      now,
	}

	row := r.pool.QueryRow(ctx, query, args)

	var t domain.Topic
	var pJSON []byte
	err = row.Scan(&t.ID, &t.Title, &t.Description, &t.Category, &t.Difficulty,
		&pJSON, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating topic: %w", err)
	}

	if pJSON != nil {
		if err := json.Unmarshal(pJSON, &t.ExamplePrompts); err != nil {
			return nil, fmt.Errorf("unmarshaling example_prompts: %w", err)
		}
	}
	if t.ExamplePrompts == nil {
		t.ExamplePrompts = []string{}
	}

	return &t, nil
}

// Update persists changes to an existing topic and returns the updated topic.
func (r *PostgresTopicRepository) Update(ctx context.Context, topic *domain.Topic) (*domain.Topic, error) {
	promptsJSON, err := json.Marshal(topic.ExamplePrompts)
	if err != nil {
		return nil, fmt.Errorf("marshaling example_prompts: %w", err)
	}

	query := `UPDATE topics SET
		title = @title, description = @description, category = @category,
		difficulty = @difficulty, example_prompts = @example_prompts,
		is_active = @is_active, updated_at = @updated_at
		WHERE id = @id
		RETURNING id, title, description, category, difficulty, example_prompts,
			is_active, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":              topic.ID,
		"title":           topic.Title,
		"description":     topic.Description,
		"category":        string(topic.Category),
		"difficulty":      string(topic.Difficulty),
		"example_prompts": promptsJSON,
		"is_active":       topic.IsActive,
		"updated_at":      time.Now().UTC(),
	}

	row := r.pool.QueryRow(ctx, query, args)

	var t domain.Topic
	var pJSON []byte
	err = row.Scan(&t.ID, &t.Title, &t.Description, &t.Category, &t.Difficulty,
		&pJSON, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "topic", ID: topic.ID}
		}
		return nil, fmt.Errorf("updating topic: %w", err)
	}

	if pJSON != nil {
		if err := json.Unmarshal(pJSON, &t.ExamplePrompts); err != nil {
			return nil, fmt.Errorf("unmarshaling example_prompts: %w", err)
		}
	}
	if t.ExamplePrompts == nil {
		t.ExamplePrompts = []string{}
	}

	return &t, nil
}

// Deactivate soft-deletes a topic by setting is_active to false.
// Returns a domain.NotFoundError if the topic does not exist.
func (r *PostgresTopicRepository) Deactivate(ctx context.Context, id string) error {
	query := `UPDATE topics SET is_active = false, updated_at = @updated_at WHERE id = @id`

	args := pgx.NamedArgs{"id": id, "updated_at": time.Now().UTC()}
	ct, err := r.pool.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("deactivating topic: %w", err)
	}

	if ct.RowsAffected() == 0 {
		return &domain.NotFoundError{Resource: "topic", ID: id}
	}

	return nil
}
