# API Reference

Base URL: `http://localhost:8080`
Content-Type: `application/json` for all requests and responses.
Interactive docs: http://localhost:8080/docs

---

## Authentication

All endpoints except `/healthz`, `/docs`, `/openapi.yaml`, and the four `/auth/*` routes require authentication. Include a Bearer JWT in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

### Development Bypass: `X-Dev-User-ID`

When the server is running in development mode (`APP_ENV=development`), you can skip JWT authentication by sending the `X-Dev-User-ID` header with any valid user UUID. This is useful for local testing without going through the login flow.

```bash
curl http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H 'X-Dev-User-ID: a1b2c3d4-e5f6-7890-abcd-ef1234567890'
```

This header is completely ignored in non-development environments.

---

### POST /auth/register

Create a new user account and receive a token pair.

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address (must be unique) |
| `display_name` | string | Yes | Display name shown in the app |
| `native_language` | string | No | ISO language code (defaults to `"en"`) |
| `password` | string | Yes | Password (minimum 8 characters) |

**Response `201 Created`**

| Field | Type | Description |
|-------|------|-------------|
| `access_token` | string | Short-lived JWT for authenticating API requests |
| `refresh_token` | string | Long-lived opaque token for obtaining new access tokens |
| `expires_in` | integer | Access token lifetime in seconds |
| `user` | User | The newly created user object |

**Errors**

| Status | Code | When |
|--------|------|------|
| 409 | `conflict` | Email is already registered |
| 422 | `validation_error` | Required field missing or invalid (e.g., password too short) |

**Example**

```bash
curl -X POST http://localhost:8080/auth/register \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "lukas@example.com",
    "display_name": "Lukas",
    "native_language": "en",
    "password": "securepassword123"
  }'
```

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2g...",
  "expires_in": 900,
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "email": "lukas@example.com",
    "display_name": "Lukas",
    "native_language": "en",
    "profile_score": 0,
    "created_at": "2026-04-14T10:00:00Z",
    "updated_at": "2026-04-14T10:00:00Z"
  }
}
```

---

### POST /auth/login

Authenticate with email and password. Returns a token pair.

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address |
| `password` | string | Yes | User's password |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `access_token` | string | Short-lived JWT |
| `refresh_token` | string | Long-lived opaque token |
| `expires_in` | integer | Access token lifetime in seconds |
| `user` | User | The authenticated user object |

**Errors**

| Status | Code | When |
|--------|------|------|
| 401 | `unauthorized` | Invalid email or password |
| 422 | `validation_error` | Email or password is empty |

**Example**

```bash
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "lukas@example.com",
    "password": "securepassword123"
  }'
```

---

### POST /auth/refresh

Exchange a valid refresh token for a new token pair. The old refresh token is revoked (rotation).

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `refresh_token` | string | Yes | The refresh token from a previous login or refresh |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `access_token` | string | New short-lived JWT |
| `refresh_token` | string | New long-lived opaque token (old one is revoked) |
| `expires_in` | integer | Access token lifetime in seconds |

**Errors**

| Status | Code | When |
|--------|------|------|
| 401 | `unauthorized` | Refresh token is expired or revoked |
| 422 | `validation_error` | `refresh_token` is empty |

**Example**

```bash
curl -X POST http://localhost:8080/auth/refresh \
  -H 'Content-Type: application/json' \
  -d '{"refresh_token": "dGhpcyBpcyBhIHJlZnJlc2g..."}'
```

---

### POST /auth/logout

Revoke a refresh token. Always returns 204 even if the token is invalid or already revoked.

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `refresh_token` | string | No | The refresh token to revoke (if empty, no-op) |

**Response `204 No Content`**

Empty body.

**Example**

```bash
curl -X POST http://localhost:8080/auth/logout \
  -H 'Content-Type: application/json' \
  -d '{"refresh_token": "dGhpcyBpcyBhIHJlZnJlc2g..."}'
```

---

### GET /auth/me

Returns the currently authenticated user based on the JWT token. No path parameters needed.

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Unique user identifier |
| `email` | string | User's email |
| `display_name` | string | Display name |
| `native_language` | string | Native language code |
| `role` | string | User role (`"user"` or `"admin"`) |
| `profile_score` | integer | Aggregate profile score |
| `created_at` | string (date-time) | When the user was created |
| `updated_at` | string (date-time) | When the user was last updated |

**Errors**

| Status | Code | When |
|--------|------|------|
| 401 | `unauthorized` | Missing or invalid JWT token |
| 404 | `not_found` | User from token no longer exists |

**Example**

```bash
curl http://localhost:8080/auth/me \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIs...'
```

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "email": "lukas@example.com",
  "display_name": "Lukas",
  "native_language": "en",
  "role": "user",
  "profile_score": 72,
  "created_at": "2026-04-14T10:00:00Z",
  "updated_at": "2026-04-14T10:00:00Z"
}
```

---

## Health

### GET /healthz

Returns the current health status of the API, including database and cache connectivity.

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `status` | string | `"ok"` when all systems are healthy |
| `version` | string | Semantic version of the running server |
| `timestamp` | string (date-time) | ISO 8601 timestamp of the check |

**Response `503 Service Unavailable`**

Same shape as above, but `status` will be something other than `"ok"`.

**Example**

```bash
curl http://localhost:8080/healthz
```

```json
{
  "status": "ok",
  "version": "0.1.0",
  "timestamp": "2026-04-13T14:30:00Z"
}
```

---

## Users

### POST /users

Register a new user account. Automatically initialises a blank profile and streak record.

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address (must be unique) |
| `display_name` | string | Yes | Display name shown in the app |
| `native_language` | string | No | ISO language code (defaults to `"en"`) |

**Response `201 Created`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Unique user identifier |
| `email` | string | User's email |
| `display_name` | string | Display name |
| `native_language` | string | Native language code |
| `created_at` | string (date-time) | When the user was created |
| `updated_at` | string (date-time) | When the user was last updated |

**Errors**

| Status | Code | When |
|--------|------|------|
| 409 | `conflict` | Email is already registered |
| 422 | `validation_error` | `email` or `display_name` is empty |

**Example**

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "lukas@example.com",
    "display_name": "Lukas",
    "native_language": "en"
  }'
```

```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "email": "lukas@example.com",
  "display_name": "Lukas",
  "native_language": "en",
  "created_at": "2026-04-13T14:30:00Z",
  "updated_at": "2026-04-13T14:30:00Z"
}
```

---

### GET /users/{user_id}

Retrieve a user by their unique identifier.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `user_id` | string (uuid) | The user's unique identifier |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Unique user identifier |
| `email` | string | User's email |
| `display_name` | string | Display name |
| `native_language` | string | Native language code |
| `created_at` | string (date-time) | When the user was created |
| `updated_at` | string (date-time) | When the user was last updated |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | User does not exist |

**Example**

```bash
curl http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

---

### PUT /users/{user_id}

Update mutable fields on a user. Only non-null fields in the request body are applied (partial update).

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `user_id` | string (uuid) | The user's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `display_name` | string | No | New display name (must not be empty if provided) |
| `native_language` | string | No | New native language code (must not be empty if provided) |

**Response `200 OK`**

Returns the full updated User object (same shape as GET /users/{user_id}).

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 404 | `not_found` | User does not exist |
| 422 | `validation_error` | A provided field is an empty string |

**Example**

```bash
curl -X PUT http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H 'Content-Type: application/json' \
  -d '{"display_name": "Lukas M."}'
```

---

### GET /users/{user_id}/profile

Retrieve the full proficiency profile and streak data for a user. If no profile or streak record exists yet, sensible defaults (zero scores, empty weak spots, zero streak) are returned.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `user_id` | string (uuid) | The user's unique identifier |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Profile record identifier |
| `user_id` | string (uuid) | Owning user |
| `grammar_score` | number | Grammar proficiency score (0-100) |
| `vocabulary_score` | number | Vocabulary proficiency score (0-100) |
| `fluency_score` | number | Fluency proficiency score (0-100) |
| `weak_spots` | string[] | List of grammar categories the user struggles with. Values: `konjunktiv_ii`, `genitive`, `word_order`, `articles`, `prepositions`, `other` |
| `preferences` | object | Key-value map of user preferences |
| `total_conversations` | integer | Total completed conversations |
| `total_corrections` | integer | Total corrections received |
| `current_streak` | integer | Current daily practice streak |
| `longest_streak` | integer | All-time longest streak |
| `last_activity_date` | string (date-time) or null | Date of last practice session |
| `created_at` | string (date-time) | When the profile was created |
| `updated_at` | string (date-time) | When the profile was last updated |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | User does not exist |

**Example**

```bash
curl http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890/profile
```

```json
{
  "id": "p-uuid",
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "grammar_score": 72.5,
  "vocabulary_score": 80.0,
  "fluency_score": 68.3,
  "weak_spots": ["konjunktiv_ii", "genitive"],
  "preferences": {},
  "total_conversations": 14,
  "total_corrections": 43,
  "current_streak": 5,
  "longest_streak": 12,
  "last_activity_date": "2026-04-12T00:00:00Z",
  "created_at": "2026-03-01T10:00:00Z",
  "updated_at": "2026-04-12T18:45:00Z"
}
```

---

### GET /users/{user_id}/stats

Retrieve a lightweight summary of the user's proficiency scores and correction counts. This is a subset of the profile endpoint, intended for dashboard widgets.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `user_id` | string (uuid) | The user's unique identifier |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `total_conversations` | integer | Total completed conversations |
| `total_corrections` | integer | Total corrections received |
| `grammar_score` | number | Grammar proficiency score (0-100) |
| `vocabulary_score` | number | Vocabulary proficiency score (0-100) |
| `fluency_score` | number | Fluency proficiency score (0-100) |
| `weak_spots` | string[] | Grammar categories the user struggles with |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | User does not exist |

**Example**

```bash
curl http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890/stats
```

```json
{
  "total_conversations": 14,
  "total_corrections": 43,
  "grammar_score": 72.5,
  "vocabulary_score": 80.0,
  "fluency_score": 68.3,
  "weak_spots": ["konjunktiv_ii", "genitive"]
}
```

---

### GET /users/{user_id}/conversations

List conversations for a specific user with pagination and optional status filtering.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `user_id` | string (uuid) | The user's unique identifier |

**Query parameters**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `limit` | integer | `20` | Number of results per page (max 100) |
| `offset` | integer | `0` | Number of results to skip |
| `status` | string | -- | Filter by conversation status: `active`, `completed`, `abandoned` |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `data` | Conversation[] | Array of conversation objects |
| `total` | integer | Total matching conversations |
| `has_more` | boolean | Whether more results exist beyond this page |

Each conversation object:

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Conversation identifier |
| `user_id` | string (uuid) | Owning user |
| `topic_id` | string (uuid) or null | Linked topic, if any |
| `status` | string | `active`, `completed`, or `abandoned` |
| `proficiency_score` | number or null | Score assigned on completion (0-100) |
| `started_at` | string (date-time) | When the conversation started |
| `ended_at` | string (date-time) or null | When the conversation ended |
| `created_at` | string (date-time) | Record creation timestamp |
| `updated_at` | string (date-time) | Record update timestamp |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | User does not exist |

**Example**

```bash
curl "http://localhost:8080/users/a1b2c3d4-e5f6-7890-abcd-ef1234567890/conversations?limit=5&status=completed"
```

---

## Topics

### GET /topics

List conversation topics with pagination and optional filtering by category, difficulty, and active status.

**Query parameters**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `limit` | integer | `20` | Number of results per page (max 100) |
| `offset` | integer | `0` | Number of results to skip |
| `category` | string | -- | Filter by category: `politics`, `culture`, `daily_life`, `professional`, `academic` |
| `difficulty` | string | -- | Filter by CEFR level: `b2`, `c1`, `c2` |
| `is_active` | boolean | -- | Filter by active status |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `data` | Topic[] | Array of topic objects |
| `total` | integer | Total matching topics |
| `has_more` | boolean | Whether more results exist beyond this page |

Each topic object:

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Topic identifier |
| `title` | string | Short topic title |
| `description` | string | Detailed description of the scenario |
| `category` | string | One of: `politics`, `culture`, `daily_life`, `professional`, `academic` |
| `difficulty` | string | CEFR level: `b2`, `c1`, or `c2` |
| `example_prompts` | string[] | Sample conversation starters |
| `is_active` | boolean | Whether the topic is available for new conversations |
| `created_at` | string (date-time) | Record creation timestamp |
| `updated_at` | string (date-time) | Record update timestamp |

**Example**

```bash
curl "http://localhost:8080/topics?category=culture&difficulty=c1&limit=10"
```

---

### POST /topics

Create a new conversation topic. **Requires admin role.**

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | Yes | Short topic title |
| `description` | string | Yes | Detailed scenario description |
| `category` | string | Yes | One of: `politics`, `culture`, `daily_life`, `professional`, `academic` |
| `difficulty` | string | Yes | CEFR level: `b2`, `c1`, or `c2` |
| `example_prompts` | string[] | Yes | At least one example conversation starter |

**Response `201 Created`**

Returns the full Topic object (same shape as listed in GET /topics).

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 422 | `validation_error` | Required field missing, invalid category/difficulty, or empty example_prompts |

**Example**

```bash
curl -X POST http://localhost:8080/topics \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Debating Climate Policy",
    "description": "Discuss Germany'\''s Energiewende and debate the trade-offs between economic growth and environmental protection.",
    "category": "politics",
    "difficulty": "c1",
    "example_prompts": [
      "Was halten Sie von der Abschaltung der Kernkraftwerke?",
      "Sollte Deutschland schneller auf erneuerbare Energien umsteigen?"
    ]
  }'
```

---

### GET /topics/{topic_id}

Retrieve a single topic by its identifier.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `topic_id` | string (uuid) | The topic's unique identifier |

**Response `200 OK`**

Returns the full Topic object.

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | Topic does not exist |

**Example**

```bash
curl http://localhost:8080/topics/b2c3d4e5-f6a7-8901-bcde-f12345678901
```

---

### PUT /topics/{topic_id}

Update an existing topic. Only non-null fields in the request body are applied (partial update). **Requires admin role.**

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `topic_id` | string (uuid) | The topic's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | No | New title (must not be empty if provided) |
| `description` | string | No | New description (must not be empty if provided) |
| `category` | string | No | New category (must be valid if provided) |
| `difficulty` | string | No | New CEFR level (must be valid if provided) |
| `example_prompts` | string[] | No | Replacement prompts (must have at least one if provided) |
| `is_active` | boolean | No | Set active/inactive status |

**Response `200 OK`**

Returns the full updated Topic object.

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 404 | `not_found` | Topic does not exist |
| 422 | `validation_error` | A provided field fails validation |

**Example**

```bash
curl -X PUT http://localhost:8080/topics/b2c3d4e5-f6a7-8901-bcde-f12345678901 \
  -H 'Content-Type: application/json' \
  -d '{"difficulty": "c2"}'
```

---

### DELETE /topics/{topic_id}

Soft-delete a topic by setting `is_active` to false. The topic is not physically removed and can be reactivated via PUT. **Requires admin role.**

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `topic_id` | string (uuid) | The topic's unique identifier |

**Response `204 No Content`**

Empty body on success.

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | Topic does not exist |

**Example**

```bash
curl -X DELETE http://localhost:8080/topics/b2c3d4e5-f6a7-8901-bcde-f12345678901
```

---

## Conversations

### POST /conversations

Start a new conversation session. The conversation begins in `active` status. Optionally link it to a topic.

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | string (uuid) | Yes | The user starting the conversation |
| `topic_id` | string (uuid) | No | Topic to use as a conversation starter |

**Response `201 Created`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Conversation identifier |
| `user_id` | string (uuid) | Owning user |
| `topic_id` | string (uuid) or null | Linked topic |
| `status` | string | Always `"active"` for new conversations |
| `proficiency_score` | number or null | Always null for new conversations |
| `started_at` | string (date-time) | When the conversation started |
| `ended_at` | string (date-time) or null | Always null for new conversations |
| `created_at` | string (date-time) | Record creation timestamp |
| `updated_at` | string (date-time) | Record update timestamp |

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | `user_id` is missing or JSON is malformed |
| 404 | `not_found` | User does not exist |

**Example**

```bash
curl -X POST http://localhost:8080/conversations \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "topic_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901"
  }'
```

---

### GET /conversations/{conversation_id}

Retrieve a conversation along with its full message history, ordered by sequence number.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Conversation identifier |
| `user_id` | string (uuid) | Owning user |
| `topic_id` | string (uuid) or null | Linked topic |
| `status` | string | `active`, `completed`, or `abandoned` |
| `proficiency_score` | number or null | Score assigned on completion |
| `started_at` | string (date-time) | When the conversation started |
| `ended_at` | string (date-time) or null | When the conversation ended |
| `created_at` | string (date-time) | Record creation timestamp |
| `updated_at` | string (date-time) | Record update timestamp |
| `messages` | Message[] | Ordered list of messages in the conversation |

Each message object:

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Message identifier |
| `conversation_id` | string (uuid) | Parent conversation |
| `role` | string | `"user"` or `"assistant"` |
| `content` | string | Message text |
| `token_count` | integer or null | Token count (set for assistant messages) |
| `sequence_number` | integer | Order within the conversation (1-based) |
| `created_at` | string (date-time) | When the message was created |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | Conversation does not exist |

**Example**

```bash
curl http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012
```

---

### POST /conversations/{conversation_id}/messages

Append a message to an active conversation. Use this for low-level message persistence without invoking the AI tutor. For interactive practice, use POST /conversations/{conversation_id}/chat instead.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `role` | string | Yes | `"user"` or `"assistant"` |
| `content` | string | Yes | Message text (must not be empty) |
| `token_count` | integer | No | Optional token count |

**Response `201 Created`**

Returns the full Message object (same shape as in GET /conversations/{conversation_id}).

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 404 | `not_found` | Conversation does not exist |
| 422 | `validation_error` | Conversation is not active, invalid role, or empty content |

**Example**

```bash
curl -X POST http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/messages \
  -H 'Content-Type: application/json' \
  -d '{
    "role": "user",
    "content": "Ich finde, dass die Energiewende zu langsam vorangeht."
  }'
```

---

### PUT /conversations/{conversation_id}/complete

Mark an active conversation as completed and assign a proficiency score. This also updates the user's daily practice streak.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `proficiency_score` | number | Yes | Score between 0 and 100 |

**Response `200 OK`**

Returns the full updated Conversation object. `status` will be `"completed"`, `ended_at` will be set, and `proficiency_score` will contain the submitted value.

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 404 | `not_found` | Conversation does not exist |
| 422 | `validation_error` | Conversation is not active, or score is outside 0-100 |

**Example**

```bash
curl -X PUT http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/complete \
  -H 'Content-Type: application/json' \
  -d '{"proficiency_score": 78.5}'
```

---

### GET /conversations/{conversation_id}/summary

Retrieve an AI-generated summary for a conversation. Returns a cached summary if available, otherwise generates one via the AI tutor. Requires the AI tutor service to be configured.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `summary` | string | AI-generated summary of the conversation |

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | Conversation does not exist |
| 503 | `service_unavailable` | AI tutor is not configured or unreachable |

**Example**

```bash
curl http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/summary \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIs...'
```

```json
{
  "summary": "The user practiced discussing German energy policy. Grammar was generally strong but Konjunktiv II usage needs improvement."
}
```

---

## Tutor

### POST /conversations/{conversation_id}/chat

Send a message to the AI tutor within an active conversation. The tutor responds in German, and the API automatically extracts grammar/vocabulary corrections from the user's message. Both the user message and assistant reply are persisted as conversation messages.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | string (uuid) | Yes | The user sending the message |
| `content` | string | Yes | The user's German text (must not be empty) |

**Response `200 OK`**

| Field | Type | Description |
|-------|------|-------------|
| `assistant_message` | Message | The AI tutor's reply (full Message object) |
| `corrections` | Correction[] or null | Corrections found in the user's message (may be null if extraction fails gracefully) |

Each correction object:

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (uuid) | Correction identifier |
| `message_id` | string (uuid) | The user message that was corrected |
| `conversation_id` | string (uuid) | Parent conversation |
| `user_id` | string (uuid) | Owning user |
| `original_text` | string | The incorrect text from the user's message |
| `corrected_text` | string | The corrected version |
| `explanation_de` | string | Explanation in German |
| `explanation_en` | string | Explanation in English |
| `severity` | string | `"minor"`, `"major"`, or `"critical"` |
| `grammar_category` | string or null | Grammar area: `konjunktiv_ii`, `genitive`, `word_order`, `articles`, `prepositions`, `other` |
| `created_at` | string (date-time) | When the correction was created |

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | `user_id` or `content` is missing, or JSON is malformed |
| 404 | `not_found` | Conversation does not exist |
| 422 | `validation_error` | Conversation is not active, or content is empty |
| 503 | `service_unavailable` | AI tutor is not configured or unreachable |

**Example**

```bash
curl -X POST http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/chat \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "content": "Ich denke, dass wir mehr auf die Umwelt achten sollen."
  }'
```

```json
{
  "assistant_message": {
    "id": "msg-uuid-2",
    "conversation_id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "role": "assistant",
    "content": "Das ist ein wichtiger Punkt! Wenn Sie sagen, dass wir mehr auf die Umwelt achten sollten, meinen Sie damit spezifisch die deutsche Klimapolitik?",
    "token_count": 312,
    "sequence_number": 4,
    "created_at": "2026-04-13T14:35:00Z"
  },
  "corrections": [
    {
      "id": "corr-uuid-1",
      "message_id": "msg-uuid-1",
      "conversation_id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
      "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "original_text": "sollen",
      "corrected_text": "sollten",
      "explanation_de": "Im Konjunktiv II drueckt man Wuensche und hoefliche Vorschlaege aus. 'Sollten' ist hier die korrekte Form.",
      "explanation_en": "Konjunktiv II is used for wishes and polite suggestions. 'Sollten' is the correct form here.",
      "severity": "major",
      "grammar_category": "konjunktiv_ii",
      "created_at": "2026-04-13T14:35:00Z"
    }
  ]
}
```

---

## Corrections

### GET /conversations/{conversation_id}/corrections

List all grammar and vocabulary corrections for a conversation.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Response `200 OK`**

Returns an array of Correction objects (same shape as documented in the Tutor section above).

**Errors**

| Status | Code | When |
|--------|------|------|
| 404 | `not_found` | Conversation does not exist |

**Example**

```bash
curl http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/corrections
```

```json
[
  {
    "id": "corr-uuid-1",
    "message_id": "msg-uuid-1",
    "conversation_id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "original_text": "sollen",
    "corrected_text": "sollten",
    "explanation_de": "Konjunktiv II fuer Vorschlaege.",
    "explanation_en": "Konjunktiv II for suggestions.",
    "severity": "major",
    "grammar_category": "konjunktiv_ii",
    "created_at": "2026-04-13T14:35:00Z"
  }
]
```

---

### POST /conversations/{conversation_id}/corrections

Manually create a correction attached to a specific message in a conversation. This is typically used by administrative tools; the POST /conversations/{conversation_id}/chat endpoint creates corrections automatically.

**Path parameters**

| Param | Type | Description |
|-------|------|-------------|
| `conversation_id` | string (uuid) | The conversation's unique identifier |

**Request body**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `message_id` | string (uuid) | Yes | The message this correction applies to |
| `original_text` | string | Yes | The incorrect text |
| `corrected_text` | string | Yes | The corrected version |
| `explanation_de` | string | Yes | Explanation in German |
| `explanation_en` | string | Yes | Explanation in English |
| `severity` | string | Yes | `"minor"`, `"major"`, or `"critical"` |
| `grammar_category` | string | No | Grammar area: `konjunktiv_ii`, `genitive`, `word_order`, `articles`, `prepositions`, `other` |

**Response `201 Created`**

Returns the full Correction object.

**Errors**

| Status | Code | When |
|--------|------|------|
| 400 | `bad_request` | Malformed JSON body |
| 404 | `not_found` | Conversation does not exist |
| 422 | `validation_error` | Required field missing or invalid severity value |

**Example**

```bash
curl -X POST http://localhost:8080/conversations/c3d4e5f6-a7b8-9012-cdef-123456789012/corrections \
  -H 'Content-Type: application/json' \
  -d '{
    "message_id": "msg-uuid-1",
    "original_text": "wegen dem Wetter",
    "corrected_text": "wegen des Wetters",
    "explanation_de": "Die Praeposition wegen verlangt den Genitiv.",
    "explanation_en": "The preposition wegen requires the genitive case.",
    "severity": "major",
    "grammar_category": "genitive"
  }'
```

---

## Common Error Response

All errors follow a consistent shape:

```json
{
  "error": "<error_code>",
  "message": "<human-readable description>"
}
```

### Error codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `bad_request` | Malformed JSON body or missing required top-level field |
| 403 | `forbidden` | User is not authorized to access the requested resource |
| 404 | `not_found` | The requested resource does not exist |
| 409 | `conflict` | The operation conflicts with existing state (e.g., duplicate email) |
| 422 | `validation_error` | A field failed domain validation (the `message` field contains details) |
| 500 | `internal_error` | An unexpected server error occurred (details are logged server-side, not exposed to clients) |
| 503 | `service_unavailable` | A downstream dependency (AI tutor, database) is unreachable |
