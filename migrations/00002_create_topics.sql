-- +goose Up
CREATE TABLE topics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL,
    difficulty TEXT NOT NULL,
    example_prompts JSONB NOT NULL DEFAULT '[]',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_topics_category CHECK (category IN ('politics', 'culture', 'daily_life', 'professional', 'academic')),
    CONSTRAINT chk_topics_difficulty CHECK (difficulty IN ('b2', 'c1', 'c2'))
);

CREATE INDEX idx_topics_category ON topics (category);
CREATE INDEX idx_topics_difficulty ON topics (difficulty);
CREATE INDEX idx_topics_is_active ON topics (is_active);

-- +goose Down
DROP TABLE IF EXISTS topics;
