# API Routes

All authenticated routes require a valid JWT issued by the Auth service, sent as `Authorization: Bearer <token>`. The JWT is validated against the Auth service's JWKS endpoint.

Swagger UI is available at `/swagger/index.html` when the server is running.

---

## POST /api/v1/posts (authenticated)

Create a post authored by the authenticated user.

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `content` | string | Required. Non-empty. |
| `media_url` | string | Optional. At most 255 characters. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created post. `Location` header points to the new resource. |
| `400 Bad Request` | Missing or invalid field, unknown fields, or multiple JSON objects. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `413 Request Entity Too Large` | Body exceeds 1 MiB. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /api/v1/posts/{id} (authenticated)

Get a post by ID. Any authenticated user can read it.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns the post. |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Post does not exist. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /api/v1/users/{userId}/posts (authenticated)

Get all posts authored by a user, newest first.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `userId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns an array of posts (empty array if none). |
| `400 Bad Request` | Invalid user ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## DELETE /api/v1/posts/{id} (authenticated)

Permanently delete a post. Only its author can delete it.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Post deleted. |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `403 Forbidden` | Authenticated user is not the post author. |
| `404 Not Found` | Post does not exist. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/posts/{postId}/likes (authenticated)

Like a post.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created like. |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Post does not exist. |
| `409 Conflict` | User already liked this post. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /api/v1/posts/{postId}/likes (authenticated)

Get all likes on a post, newest first.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns an array of likes (empty array if none). |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## DELETE /api/v1/posts/{postId}/likes (authenticated)

Remove the authenticated user's like from a post.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Like removed. |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Like not found (user hadn't liked this post). |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/posts/{postId}/comments (authenticated)

Create a comment on a post.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `content` | string | Required. 1–2000 characters. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created comment. |
| `400 Bad Request` | Invalid post ID, missing/invalid content, unknown fields, or multiple JSON objects. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Post does not exist. |
| `413 Request Entity Too Large` | Body exceeds 1 MiB. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/posts/{postId}/bookmarks (authenticated)

Bookmark a post for the authenticated user.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created bookmark. |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Post does not exist. |
| `409 Conflict` | User already bookmarked this post. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## DELETE /api/v1/posts/{postId}/bookmarks (authenticated)

Remove a post from the authenticated user's bookmarks. Idempotent: always returns 204 whether or not the bookmark existed.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `204 No Content` | Bookmark removed (or was already absent). |
| `400 Bad Request` | Invalid post ID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/posts/{postId}/reports (authenticated)

Report a post. A user can only report a given post once.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `reason` | string | Required. One of: `spam`, `abuse`, `other`. |
| `details` | string | Optional. Free-text description. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created report. |
| `400 Bad Request` | Invalid post ID, missing/invalid reason, invalid JSON. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Post does not exist. |
| `409 Conflict` | User already reported this post. |
| `413 Request Entity Too Large` | Body exceeds 1 MiB. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## POST /api/v1/posts/{postId}/comments/{commentId}/reports (authenticated)

Report a comment. The comment must belong to the given post. A user can only report a given comment once.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `postId` | string | Required. Valid non-nil UUID. |
| `commentId` | string | Required. Valid non-nil UUID. |

**Request body:**

| Field | Type | Rules |
| --- | --- | --- |
| `reason` | string | Required. One of: `spam`, `abuse`, `other`. |
| `details` | string | Optional. Free-text description. |

**Responses:**

| Status | Description |
| --- | --- |
| `201 Created` | Returns the created report (with `comment_id`, without `post_id`). |
| `400 Bad Request` | Invalid post/comment ID, missing/invalid reason, invalid JSON. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Comment does not exist or does not belong to the given post. |
| `409 Conflict` | User already reported this comment. |
| `413 Request Entity Too Large` | Body exceeds 1 MiB. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

**Notes:**

- Same logic as `POST /api/v1/posts/{postId}/reports`, applied to a comment.
- The report table stores either `post_id` or `comment_id`, never both (enforced by a CHECK constraint).
- A unique constraint on `(reporter_id, comment_id)` prevents duplicate reports.

---

## GET /api/v1/profiles/me/bookmarks (authenticated)

List the authenticated user's bookmarks.

**Query parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `type` | string | Optional. Default: `posts`. Accepted: `posts`, `agents`. |

**Response body (`200 OK` for `type=posts`):**

```json
{
  "type": "posts",
  "items": [
    {
      "id": "...",
      "post_id": "...",
      "user_id": "...",
      "created_at": "..."
    }
  ]
}
```

**Response body (`200 OK` for `type=agents`):**

```json
{
  "type": "agents",
  "items": [
    {
      "id": "...",
      "name": "...",
      "creator_id": "...",
      "category": "...",
      "agent_type": "...",
      "runtime": "...",
      "created_at": "...",
      "updated_at": "..."
    }
  ]
}
```

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "type": "...", "items": [...] }`. Items are newest first; empty array if none. |
| `400 Bad Request` | Invalid type value. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `502 Bad Gateway` | Marketplace service unreachable (only for `type=agents`). |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

> **Note:** `type=agents` calls the marketplace service (`GET /api/v1/profiles/me/saved-agents`), forwarding the user's JWT. Social requires `MARKETPLACE_URL` in its environment (defaults to `http://localhost:8081`).

---

## GET /api/v1/profiles/me (authenticated)

Get the authenticated user's profile.

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns the profile. |
| `400 Bad Request` | Invalid user ID in JWT. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Profile not created yet. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## PATCH /api/v1/profiles/me (authenticated)

Update the authenticated user's profile. Omitted fields are left unchanged; `username` cannot be changed.

**Body:**

| Field | Type | Rules |
| --- | --- | --- |
| `display_name` | string | Optional. At most 100 characters. |
| `bio` | string | Optional. |
| `avatar_url` | string | Optional. Valid URL, at most 500 characters. |
| `github_url` | string | Optional. Valid URL, at most 500 characters. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns the updated profile. |
| `400 Bad Request` | Invalid body or field. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Profile not created yet. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /api/v1/profiles/{userId} (public, optional auth)

Get a user's public profile with follower and following counts.

Authentication is optional. Without an `Authorization` header the profile is returned without `is_following`. With a valid Bearer token, `is_following` tells whether the caller follows this profile. An invalid token returns `401`.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `userId` | string | Required. Valid non-nil UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns the profile with `followers_count`, `following_count` and, when authenticated, `is_following`. |
| `400 Bad Request` | Invalid user ID format. |
| `401 Unauthorized` | `Authorization` header sent with an invalid token. |
| `404 Not Found` | Profile does not exist. |
| `500 Internal Server Error` | Unexpected error (logged server-side). |

---

## GET /health

Health check.

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "status": "ok" }` |

---

## GET /ready

Readiness check (verifies database connectivity).

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | `{ "status": "ok" }` |
| `503 Service Unavailable` | `{ "status": "unavailable" }` |
