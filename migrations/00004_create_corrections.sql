-- +goose Up
CREATE TABLE corrections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id UUID NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    original_text TEXT NOT NULL,
    corrected_text TEXT NOT NULL,
    explanation_de TEXT NOT NULL,
    explanation_en TEXT NOT NULL,
    severity TEXT NOT NULL,
    grammar_category TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_corrections_severity CHECK (severity IN ('minor', 'major', 'critical'))
);

CREATE INDEX idx_corrections_conversation_id ON corrections (conversation_id);
CREATE INDEX idx_corrections_user_id ON corrections (user_id);
CREATE INDEX idx_corrections_severity ON corrections (severity);
CREATE INDEX idx_corrections_grammar_category ON corrections (grammar_category);

-- +goose Down
DROP TABLE IF EXISTS corrections;
