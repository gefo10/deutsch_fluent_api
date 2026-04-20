# Data Model

All entities are stored in PostgreSQL. UUIDs are generated server-side via `gen_random_uuid()`.

---

## Users

The root entity. Created via `POST /auth/register` or `POST /users`.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| email | text | Unique |
| display_name | text | |
| native_language | text | ISO code, default `en` |
| profile_score | integer | Overall score, default 0. +5 on conversation completion, -1 per correction (floor 0) |
| role | text | `user` or `admin`, default `user` |
| password_hash | text | Nullable, bcrypt hash |
| created_at | timestamptz | |
| updated_at | timestamptz | |

---

## Topics

Conversation scenarios. Used as optional starting points for a conversation.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| title | text | e.g. "Am Bahnhof" |
| description | text | |
| category | text | `politics` `culture` `daily_life` `professional` `academic` |
| difficulty | text | `b2` `c1` `c2` |
| example_prompts | jsonb (string[]) | Starter sentences for the user |
| is_active | bool | Soft-delete flag |
| created_at | timestamptz | |
| updated_at | timestamptz | |

---

## Conversations

A session between one user and the AI tutor. May be linked to a Topic.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| user_id | UUID → users | |
| topic_id | UUID → topics | Nullable — free conversation if null |
| status | text | `active` `completed` `abandoned` |
| proficiency_score | numeric(4,2) | Nullable — set when completed |
| started_at | timestamptz | |
| ended_at | timestamptz | Nullable |
| created_at | timestamptz | |
| updated_at | timestamptz | |

---

## Messages

Individual turns within a conversation. Ordered by `sequence_number`.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| conversation_id | UUID → conversations | |
| role | text | `user` or `assistant` |
| content | text | Raw message text |
| token_count | integer | Nullable — set on assistant messages |
| sequence_number | integer | Monotonically increasing per conversation |
| created_at | timestamptz | |

---

## Corrections

Grammar and vocabulary errors found in a user message. Linked to the specific message they came from.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| message_id | UUID → messages | The user message that contained the error |
| conversation_id | UUID → conversations | Denormalised for easy querying |
| user_id | UUID → users | Denormalised for easy querying |
| original_text | text | The incorrect snippet |
| corrected_text | text | The corrected version |
| explanation_de | text | Explanation in German |
| explanation_en | text | Explanation in English |
| severity | text | `minor` `major` `critical` |
| grammar_category | text | Nullable: `konjunktiv_ii` `genitive` `word_order` `articles` `prepositions` `other` |
| created_at | timestamptz | |

---

## User Profiles

One per user. Tracks accumulated proficiency scores and known weak spots.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| user_id | UUID → users | Unique (1:1 with users) |
| grammar_score | numeric(4,2) | 0–100 |
| vocabulary_score | numeric(4,2) | 0–100 |
| fluency_score | numeric(4,2) | 0–100 |
| weak_spots | jsonb (string[]) | Array of grammar_category values |
| preferences | jsonb (object) | Arbitrary key-value user preferences |
| total_conversations | integer | |
| total_corrections | integer | |
| created_at | timestamptz | |
| updated_at | timestamptz | |

---

## User Streaks

One per user. Tracks daily practice consistency.

| Field | Type | Notes |
|-------|------|-------|
| id | UUID | Primary key |
| user_id | UUID → users | Unique (1:1 with users) |
| current_streak | integer | Consecutive days with at least one completed conversation |
| longest_streak | integer | All-time best streak |
| last_activity_date | date | Nullable until first activity |
| created_at | timestamptz | |
| updated_at | timestamptz | |

---

## Entity Relationships

```
users ──────────────────────────────────────────┐
  │                                              │
  ├── user_profiles (1:1)                        │
  ├── user_streaks (1:1)                         │
  └── conversations (1:many)                     │
          │                                      │
          ├── [topic_id] → topics (many:1)       │
          ├── messages (1:many)                  │
          │       └── corrections (1:many) ──────┘
          └── corrections (1:many, denormalised)
```

---

## Severity Levels

| Level | Meaning |
|-------|---------|
| `minor` | Awkward phrasing but meaning is clear |
| `major` | Significantly impedes clarity |
| `critical` | Grammatically wrong |

## Grammar Categories

| Category | Example errors |
|----------|---------------|
| `konjunktiv_ii` | Wrong or missing subjunctive II forms |
| `genitive` | Wrong genitive case construction |
| `word_order` | Verb-second rule, subordinate clause order |
| `articles` | Wrong gender or case for der/die/das |
| `prepositions` | Wrong preposition or case after preposition |
| `other` | Vocabulary, spelling, punctuation |
