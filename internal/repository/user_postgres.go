package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// isUniqueViolation returns true when err is a PostgreSQL unique constraint violation (code 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// PostgresUserRepository implements UserRepository using PostgreSQL via pgxpool.
type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresUserRepository creates a new PostgresUserRepository with the given connection pool.
func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

// Create inserts a new user record. Returns a domain.ConflictError if the email is already taken.
func (r *PostgresUserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	query := `INSERT INTO users (id, email, display_name, native_language, password_hash, role)
		VALUES (@id, @email, @display_name, @native_language, @password_hash, @role)
		RETURNING id, email, display_name, native_language, profile_score, role, created_at, updated_at`

	var passwordHash *string
	if user.PasswordHash != "" {
		passwordHash = &user.PasswordHash
	}

	role := user.Role
	if role == "" {
		role = "user"
	}

	args := pgx.NamedArgs{
		"id":              user.ID,
		"email":           user.Email,
		"display_name":    user.DisplayName,
		"native_language": user.NativeLanguage,
		"password_hash":   passwordHash,
		"role":            role,
	}

	row := r.pool.QueryRow(ctx, query, args)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.NativeLanguage, &u.ProfileScore, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, &domain.ConflictError{Resource: "user", Message: "email already registered"}
		}
		return nil, fmt.Errorf("inserting user: %w", err)
	}

	return &u, nil
}

// GetByID retrieves a user by their unique identifier.
// Returns a domain.NotFoundError if the user does not exist.
func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	query := `SELECT id, email, display_name, native_language, profile_score, role, created_at, updated_at
		FROM users WHERE id = @id`

	args := pgx.NamedArgs{"id": id}
	row := r.pool.QueryRow(ctx, query, args)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.NativeLanguage, &u.ProfileScore, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "user", ID: id}
		}
		return nil, fmt.Errorf("querying user by id: %w", err)
	}

	return &u, nil
}

// GetByEmail retrieves a user by their email address, including password_hash for auth.
// Returns a domain.NotFoundError if the user does not exist.
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `SELECT id, email, display_name, native_language, profile_score, role, password_hash, created_at, updated_at
		FROM users WHERE email = @email`

	args := pgx.NamedArgs{"email": email}
	row := r.pool.QueryRow(ctx, query, args)

	var u domain.User
	var passwordHash *string
	err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.NativeLanguage, &u.ProfileScore, &u.Role, &passwordHash, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "user", ID: email}
		}
		return nil, fmt.Errorf("querying user by email: %w", err)
	}

	if passwordHash != nil {
		u.PasswordHash = *passwordHash
	}
	return &u, nil
}

// Update persists changes to an existing user's display_name and native_language.
// Returns the updated user after the write.
func (r *PostgresUserRepository) Update(ctx context.Context, user *domain.User) (*domain.User, error) {
	query := `UPDATE users
		SET display_name = @display_name, native_language = @native_language, updated_at = @updated_at
		WHERE id = @id
		RETURNING id, email, display_name, native_language, profile_score, role, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":              user.ID,
		"display_name":    user.DisplayName,
		"native_language": user.NativeLanguage,
		"updated_at":      time.Now().UTC(),
	}

	row := r.pool.QueryRow(ctx, query, args)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.NativeLanguage, &u.ProfileScore, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "user", ID: user.ID}
		}
		return nil, fmt.Errorf("updating user: %w", err)
	}

	return &u, nil
}

// GetProfile retrieves the proficiency profile for the given user.
// Returns a domain.NotFoundError if no profile exists.
func (r *PostgresUserRepository) GetProfile(ctx context.Context, userID string) (*domain.UserProfile, error) {
	query := `SELECT id, user_id, grammar_score, vocabulary_score, fluency_score,
		weak_spots, preferences, total_conversations, total_corrections, created_at, updated_at
		FROM user_profiles WHERE user_id = @user_id`

	args := pgx.NamedArgs{"user_id": userID}
	row := r.pool.QueryRow(ctx, query, args)

	var p domain.UserProfile
	var weakSpotsJSON, preferencesJSON []byte

	err := row.Scan(
		&p.ID, &p.UserID, &p.GrammarScore, &p.VocabularyScore, &p.FluencyScore,
		&weakSpotsJSON, &preferencesJSON, &p.TotalConversations, &p.TotalCorrections,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "user_profile", ID: userID}
		}
		return nil, fmt.Errorf("querying user profile: %w", err)
	}

	if weakSpotsJSON != nil {
		if err := json.Unmarshal(weakSpotsJSON, &p.WeakSpots); err != nil {
			return nil, fmt.Errorf("unmarshaling weak_spots: %w", err)
		}
	}
	if p.WeakSpots == nil {
		p.WeakSpots = []domain.GrammarCategory{}
	}

	if preferencesJSON != nil {
		if err := json.Unmarshal(preferencesJSON, &p.Preferences); err != nil {
			return nil, fmt.Errorf("unmarshaling preferences: %w", err)
		}
	}
	if p.Preferences == nil {
		p.Preferences = map[string]string{}
	}

	return &p, nil
}

// UpsertProfile creates or updates the proficiency profile for the given user.
// Uses PostgreSQL ON CONFLICT to perform an upsert on user_id.
func (r *PostgresUserRepository) UpsertProfile(ctx context.Context, profile *domain.UserProfile) (*domain.UserProfile, error) {
	weakSpotsJSON, err := json.Marshal(profile.WeakSpots)
	if err != nil {
		return nil, fmt.Errorf("marshaling weak_spots: %w", err)
	}

	preferencesJSON, err := json.Marshal(profile.Preferences)
	if err != nil {
		return nil, fmt.Errorf("marshaling preferences: %w", err)
	}

	now := time.Now().UTC()

	query := `INSERT INTO user_profiles (id, user_id, grammar_score, vocabulary_score, fluency_score,
		weak_spots, preferences, total_conversations, total_corrections, created_at, updated_at)
		VALUES (@id, @user_id, @grammar_score, @vocabulary_score, @fluency_score,
			@weak_spots, @preferences, @total_conversations, @total_corrections, @created_at, @updated_at)
		ON CONFLICT (user_id) DO UPDATE SET
			grammar_score = EXCLUDED.grammar_score,
			vocabulary_score = EXCLUDED.vocabulary_score,
			fluency_score = EXCLUDED.fluency_score,
			weak_spots = EXCLUDED.weak_spots,
			preferences = EXCLUDED.preferences,
			total_conversations = EXCLUDED.total_conversations,
			total_corrections = EXCLUDED.total_corrections,
			updated_at = EXCLUDED.updated_at
		RETURNING id, user_id, grammar_score, vocabulary_score, fluency_score,
			weak_spots, preferences, total_conversations, total_corrections, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":                  profile.ID,
		"user_id":             profile.UserID,
		"grammar_score":       profile.GrammarScore,
		"vocabulary_score":    profile.VocabularyScore,
		"fluency_score":       profile.FluencyScore,
		"weak_spots":          weakSpotsJSON,
		"preferences":         preferencesJSON,
		"total_conversations": profile.TotalConversations,
		"total_corrections":   profile.TotalCorrections,
		"created_at":          now,
		"updated_at":          now,
	}

	row := r.pool.QueryRow(ctx, query, args)

	var p domain.UserProfile
	var wsJSON, pfJSON []byte
	err = row.Scan(
		&p.ID, &p.UserID, &p.GrammarScore, &p.VocabularyScore, &p.FluencyScore,
		&wsJSON, &pfJSON, &p.TotalConversations, &p.TotalCorrections,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upserting user profile: %w", err)
	}

	if wsJSON != nil {
		if err := json.Unmarshal(wsJSON, &p.WeakSpots); err != nil {
			return nil, fmt.Errorf("unmarshaling weak_spots: %w", err)
		}
	}
	if p.WeakSpots == nil {
		p.WeakSpots = []domain.GrammarCategory{}
	}

	if pfJSON != nil {
		if err := json.Unmarshal(pfJSON, &p.Preferences); err != nil {
			return nil, fmt.Errorf("unmarshaling preferences: %w", err)
		}
	}
	if p.Preferences == nil {
		p.Preferences = map[string]string{}
	}

	return &p, nil
}

// UpdateProfileScore atomically adjusts a user's profile_score by delta, floored at 0.
// Returns a domain.NotFoundError if the user does not exist.
func (r *PostgresUserRepository) UpdateProfileScore(ctx context.Context, userID string, delta int) error {
	query := `UPDATE users SET profile_score = GREATEST(0, profile_score + @delta), updated_at = now()
		WHERE id = @id`

	args := pgx.NamedArgs{
		"id":    userID,
		"delta": delta,
	}

	ct, err := r.pool.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("updating profile score: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return &domain.NotFoundError{Resource: "user", ID: userID}
	}
	return nil
}

// UpdateWeakSpots appends a grammar category to the user's weak_spots array, deduplicating entries.
// Returns a domain.NotFoundError if the user profile does not exist.
func (r *PostgresUserRepository) UpdateWeakSpots(ctx context.Context, userID string, category domain.GrammarCategory) error {
	query := `UPDATE user_profiles
		SET weak_spots = (
			SELECT array_agg(DISTINCT elem)
			FROM unnest(array_append(weak_spots, @category)) AS elem
		),
		updated_at = now()
		WHERE user_id = @user_id`

	args := pgx.NamedArgs{
		"user_id":  userID,
		"category": string(category),
	}

	ct, err := r.pool.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("updating weak spots: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return &domain.NotFoundError{Resource: "user_profile", ID: userID}
	}
	return nil
}

// UpdateSkillScore atomically adjusts a specific skill score by delta, floored at 0.
// The field parameter must be one of "grammar_score", "vocabulary_score", or "fluency_score".
// Returns a domain.ValidationError if the field is invalid, or a domain.NotFoundError
// if the user profile does not exist.
func (r *PostgresUserRepository) UpdateSkillScore(ctx context.Context, userID string, field string, delta int) error {
	var query string
	switch field {
	case "grammar_score":
		query = `UPDATE user_profiles SET grammar_score = GREATEST(0, grammar_score + @delta), updated_at = now() WHERE user_id = @user_id`
	case "vocabulary_score":
		query = `UPDATE user_profiles SET vocabulary_score = GREATEST(0, vocabulary_score + @delta), updated_at = now() WHERE user_id = @user_id`
	case "fluency_score":
		query = `UPDATE user_profiles SET fluency_score = GREATEST(0, fluency_score + @delta), updated_at = now() WHERE user_id = @user_id`
	default:
		return &domain.ValidationError{Field: "field", Message: fmt.Sprintf("invalid skill score field: %s", field)}
	}

	args := pgx.NamedArgs{
		"user_id": userID,
		"delta":   delta,
	}

	ct, err := r.pool.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("updating skill score %s: %w", field, err)
	}
	if ct.RowsAffected() == 0 {
		return &domain.NotFoundError{Resource: "user_profile", ID: userID}
	}
	return nil
}

// GetStreak retrieves the streak record for the given user.
// Returns a domain.NotFoundError if no streak record exists.
func (r *PostgresUserRepository) GetStreak(ctx context.Context, userID string) (*domain.UserStreak, error) {
	query := `SELECT id, user_id, current_streak, longest_streak, last_activity_date, created_at, updated_at
		FROM user_streaks WHERE user_id = @user_id`

	args := pgx.NamedArgs{"user_id": userID}
	row := r.pool.QueryRow(ctx, query, args)

	var s domain.UserStreak
	err := row.Scan(&s.ID, &s.UserID, &s.CurrentStreak, &s.LongestStreak, &s.LastActivityDate, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &domain.NotFoundError{Resource: "user_streak", ID: userID}
		}
		return nil, fmt.Errorf("querying user streak: %w", err)
	}

	return &s, nil
}

// UpsertStreak creates or updates the streak record for the given user.
// Uses PostgreSQL ON CONFLICT to perform an upsert on user_id.
func (r *PostgresUserRepository) UpsertStreak(ctx context.Context, streak *domain.UserStreak) (*domain.UserStreak, error) {
	now := time.Now().UTC()

	query := `INSERT INTO user_streaks (id, user_id, current_streak, longest_streak, last_activity_date, created_at, updated_at)
		VALUES (@id, @user_id, @current_streak, @longest_streak, @last_activity_date, @created_at, @updated_at)
		ON CONFLICT (user_id) DO UPDATE SET
			current_streak = EXCLUDED.current_streak,
			longest_streak = EXCLUDED.longest_streak,
			last_activity_date = EXCLUDED.last_activity_date,
			updated_at = EXCLUDED.updated_at
		RETURNING id, user_id, current_streak, longest_streak, last_activity_date, created_at, updated_at`

	args := pgx.NamedArgs{
		"id":                 streak.ID,
		"user_id":            streak.UserID,
		"current_streak":     streak.CurrentStreak,
		"longest_streak":     streak.LongestStreak,
		"last_activity_date": streak.LastActivityDate,
		"created_at":         now,
		"updated_at":         now,
	}

	row := r.pool.QueryRow(ctx, query, args)

	var s domain.UserStreak
	err := row.Scan(&s.ID, &s.UserID, &s.CurrentStreak, &s.LongestStreak, &s.LastActivityDate, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upserting user streak: %w", err)
	}

	return &s, nil
}
