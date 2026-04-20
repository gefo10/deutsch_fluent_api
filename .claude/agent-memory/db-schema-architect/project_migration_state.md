---
name: Migration sequence state
description: Tracks which goose migration files exist, their numbering, and what tables/types they define
type: project
---

Last migration number: 00005

Migration inventory:
- 00001_create_users.sql — users table, pgcrypto extension
- 00002_create_topics.sql — topics table with category/difficulty CHECK constraints
- 00003_create_conversations.sql — conversations table (FK to users, topics) and messages table (FK to conversations, UNIQUE on conversation_id+sequence_number)
- 00004_create_corrections.sql — corrections table (FK to messages, conversations, users) with severity CHECK
- 00005_create_user_profiles.sql — user_profiles and user_streaks tables (both 1:1 with users via UNIQUE on user_id)

**Why:** Needed to avoid numbering collisions and type redefinition errors when adding future migrations.
**How to apply:** Next migration should be numbered 00006. No custom PostgreSQL CREATE TYPE enums exist yet — all enums are TEXT with CHECK constraints.
