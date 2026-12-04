# Social

The social networking component of ODIN. Requires Go 1.27.0 or later.

## Authentication

Auth alone signs RS256 JWTs. Social uses
[authkit-go](https://github.com/ESP-ODIN/authkit-go) to validate them through
Auth's public JWKS, including issuer, audience, expiry and issued-at.
Social has no private key or shared JWT secret.

Social depends directly on `github.com/ESP-ODIN/authkit-go` at the version pinned
in `go.mod`. No sibling checkout or local replacement is required.

One authenticator is initialized at startup and shared across requests so its
JWKS cache is reused. `POST /api/v1/posts`, `GET /api/v1/posts/{id}` and
`DELETE /api/v1/posts/{id}` are protected.

Client -> Authorization: Bearer JWT -> authkit-go RequireAuth -> RS256/JWKS validation
-> Identity.ID -> Post Handler -> Post Service -> Post Repository -> post.author_id.

The JWT `id` is Auth's USER.id, never `sub`. No Auth database access or
cross-database foreign key is involved.

## Configuration

The API loads `.env` from its working directory using godotenv; existing process
environment variables take precedence. See [.env.example](.env.example).

| Variable | Purpose | Example for both services running on the host |
| --- | --- | --- |
| HTTP_ADDR | Social listener; code default is 127.0.0.1:8080 | 127.0.0.1:8081 |
| DATABASE_URL | Required Social PostgreSQL connection | postgresql://user:password@host/dbname?sslmode=require |
| AUTH_JWKS_URL | Required public JWKS endpoint reachable by Social | http://localhost:8080/.well-known/jwks.json |
| AUTH_ISSUER | Required exact JWT issuer | http://localhost:8080 |
| AUTH_AUDIENCE | Required JWT audience | odin-api |

The example uses 8081 for Social to leave 8080 for Auth. The API connects to and
pings its own database on startup. The existing `post` table must be provisioned;
`cmd/migrate` remains a placeholder.

`GET /health` remains public and returns 200.
`GET /ready` remains public, pings PostgreSQL, and returns 200 or 503.

## Run Auth and Social locally

In the sibling Auth checkout, configure its own `.env` according to its README:
Auth's DATABASE_URL, HTTP_ADDR=127.0.0.1:8080, JWT_PRIVATE_KEY_PATH pointing to its
existing RSA private key, JWT_KEY_ID, JWT_ISSUER=http://localhost:8080 and
JWT_AUDIENCE=odin-api. The private key stays in Auth.

In a PowerShell terminal:

```powershell
Set-Location C:\Users\benis\IdeaProjects\auth
go run ./cmd/api
```

In another terminal, prepare Social's `.env` from `.env.example` if it does not
already exist, and fill in Social's DATABASE_URL:

```powershell
Set-Location C:\Users\benis\IdeaProjects\social
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
# Edit .env with the Social database URL and the three AUTH_* values above.
$env:HTTP_ADDR = '127.0.0.1:8081'
go run ./cmd/api
```

## Obtain a JWT and create a post

The inspected Auth source exposes `POST /api/v1/auth/register`; it has no login
route. Registration needs Auth's existing database schema and role ID 1.
This creates a new account and obtains its token from `data.token`:

```powershell
$email = 'social-' + [guid]::NewGuid().ToString('N') + '@example.com'
$registration = @{ email = $email; password = 'Local-test-password-123!' } | ConvertTo-Json
$auth = Invoke-RestMethod -Method Post -Uri 'http://localhost:8080/api/v1/auth/register' -ContentType 'application/json' -Body $registration
$token = $auth.data.token

$body = @{ content = 'Mon premier post ODIN'; media_url = 'https://example.com/image.jpg' } | ConvertTo-Json
$post = Invoke-RestMethod -Method Post -Uri 'http://localhost:8081/api/v1/posts' -Headers @{ Authorization = "Bearer $token" } -ContentType 'application/json' -Body $body
$post
if ($post.author_id -ne $auth.data.user.id) { throw 'Unexpected post author' }

Invoke-RestMethod http://localhost:8081/health
Invoke-RestMethod http://localhost:8081/ready
```

Successful creation returns 201, the created post and a Location header.
The body accepts `content` and optional `media_url` (at most 255 characters).
Content cannot be blank. Unknown fields, including `author_id`, are rejected.
Invalid JSON or business data returns 400; the existing 1 MiB body limit returns
413. Missing or invalid authentication returns a generic 401; unexpected
repository errors return a generic 500 without SQL details.

## Read a post

Any authenticated user can read a post by its UUID, including posts by other authors:

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8081/api/v1/posts/$($post.id)" -Headers @{ Authorization = "Bearer $token" }
```

`GET /api/v1/posts/{id}` returns 200 with the same post fields as creation.
An invalid or zero UUID returns 400, missing or invalid authentication returns 401,
an unknown post returns 404, and an unexpected storage error returns a generic 500.

## Delete a post

`DELETE /api/v1/posts/{id}` permanently deletes a publication. Only its author,
identified by the JWT `id` claim through `authkit-go`, can delete it. No request
body is needed. As in the GET example, Social runs on port 8081 (use 8090 with `make docker-dev`):

```powershell
Invoke-RestMethod -Method Delete -Uri "http://localhost:8081/api/v1/posts/$($post.id)" -Headers @{ Authorization = "Bearer $token" }
```

Success returns 204 with no body. Invalid or zero UUIDs return 400, missing or
invalid authentication returns 401, another author receives 403, and missing
posts return 404. Unexpected storage errors return a generic 500. Reading or
deleting the same post again returns 404.

## Update my profile

`PATCH /api/v1/profiles/me` updates the profile of the user identified by the JWT `id` claim.
Send only the fields to change among `display_name`, `bio`, `avatar_url` and `github_url`;
omitted fields keep their value, and an empty string clears a URL. The `username` belongs
to Auth and cannot be changed here:

```powershell
$body = @{ display_name = "John Doe"; github_url = "https://github.com/john_doe" } | ConvertTo-Json
Invoke-RestMethod -Method Patch -Uri "http://localhost:8081/api/v1/profiles/me" -Headers @{ Authorization = "Bearer $token" } -ContentType "application/json" -Body $body
```

Success returns 200 with the updated profile. A malformed body, an unknown field (such as
`username`), a `display_name` over 100 characters, or a URL that is not an absolute
`http`/`https` URL of at most 500 characters returns 400. Missing or invalid authentication
returns 401, a user without a profile gets 404, and an unexpected storage error returns a
generic 500.

## API routes

### Delete a comment (ODIN-277)

`DELETE /api/v1/posts/{postId}/comments/{commentId}` requires a valid Auth JWT.
Only the comment author or the author of its post may delete it. No body is
required. The endpoint also accepts replies, with the same authorization rules.

```powershell
Invoke-RestMethod -Method Delete -Uri "http://localhost:8090/api/v1/posts/$($post.id)/comments/$commentId" -Headers @{ Authorization = "Bearer $token" }
```

Success returns `204` with no body. Deleting a main comment automatically deletes
its replies through the existing `ON DELETE CASCADE` constraint on `parent_id`.
Deleting a reply preserves its parent. Invalid or zero UUIDs return `400`;
missing or invalid authentication returns `401`; a user who is neither the
comment author nor the post author receives `403`. A missing comment or a comment
belonging to a different post returns `404`, as does repeating a successful
deletion. Unexpected storage errors return `500`.

In Swagger, authorize with `Bearer <token>`, open DELETE, and enter both UUIDs.
Use separate test comments to verify deletion by the comment author and by the
post author. A third user's token must return `403`. On a test comment with
replies, verify that both the parent and its replies disappear after deletion.

### Update a comment (ODIN-276)

`PATCH /api/v1/posts/{postId}/comments/{commentId}` requires a valid Auth JWT.
Only the comment author may update its content, including for a reply. The body
is `{"content":"Updated comment"}` with 1 to 2000 Unicode characters, using the
same validation as comment creation. Unknown fields are rejected.

```powershell
$body = @{ content = 'Commentaire modifie' } | ConvertTo-Json
Invoke-RestMethod -Method Patch -Uri "http://localhost:8090/api/v1/posts/$($post.id)/comments/$commentId" -Headers @{ Authorization = "Bearer $token" } -ContentType 'application/json' -Body $body
```

Success returns `200` with the updated comment and a refreshed `updated_at`.
The ID, post, author, creation date and parent are preserved. No notification is
created. Invalid or zero UUIDs, invalid content or malformed JSON return `400`;
missing or invalid authentication returns `401`; another author receives `403`.
A missing comment or a comment belonging to a different post returns `404`,
including when the caller is not its author. Bodies exceeding 1 MiB return `413`,
and unexpected storage errors return `500`.

In Swagger, authorize with `Bearer <token>`, open the PATCH endpoint, enter both
UUIDs and the new content, then execute. Test with the author's token, another
user's token, and a different post UUID to verify `200`, `403`, and `404`.

### List comments on a post (ODIN-275)

`GET /api/v1/posts/{postId}/comments` requires a valid Auth JWT. It returns a JSON
array of top-level comments (`parent_id IS NULL`), oldest first. Equal timestamps
are ordered by comment ID. Each item includes the existing comment fields and
`replies_count`, the number of direct replies; replies themselves are not included.

| Query parameter | Default | Accepted values |
| --- | --- | --- |
| `limit` | `20` | Integer from 1 to 100 |
| `offset` | `0` | Non-negative integer |

For example, with Social listening on port 8090:

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8090/api/v1/posts/$($post.id)/comments?limit=20&offset=0" -Headers @{ Authorization = "Bearer $token" }
```

Use `offset=20` for the next page with the same limit. An existing post with no
comments, or an offset beyond the last comment, returns `200` with `[]`.
An unknown post returns `404`, even for an empty page. Invalid or zero post UUIDs,
invalid pagination values (including explicitly empty values) return `400`;
missing or invalid authentication returns `401`; unexpected storage errors return
`500`. This endpoint performs no database writes.

In Swagger (`/swagger/index.html`), authorize with `Bearer <token>`, open
`GET /api/v1/posts/{postId}/comments`, and supply the post UUID and optional
pagination values. The response is a plain array, without pagination metadata.

See [docs/ROUTES.md](docs/ROUTES.md) for the full list of available endpoints.

## API documentation (Swagger)

The Swagger UI is served at `http://127.0.0.1:8080/swagger/index.html` (port `8090` with
`make docker-dev`). The spec is generated from annotations on the handlers: after adding or
changing a route, annotate its handler and run `make swagger`.

See [docs/SWAGGER.md](docs/SWAGGER.md) for authentication in the UI, how to document a new route,
and troubleshooting.

## Checks and build

```sh
gofmt -w cmd config db internal
go mod tidy
go test ./...
go vet ./...
go test -race ./...
go build -o bin/ ./cmd/...
```

The API executable is `bin/api.exe` on Windows and `bin/api` on Linux and macOS.
If Make is installed, `make run`, `make test`, `make vet`,
`make build`, `make fmt`, and `make swagger` are also available.
Tests use ephemeral RSA keys, an httptest JWKS server and fake services or
repositories; no running Auth, Internet or Neon is required after dependencies
are available. The race detector requires CGO and a compatible C compiler.
The API executable is bin/api.exe on Windows, bin/api on Linux/macOS.
Make targets run, build, test, vet and fmt are also available.

## CI/CD

Chaque pull request est vérifiée automatiquement par GitHub Actions
(`.github/workflows/ci.yml`) :

- **lint** : `golangci-lint` (config commune à tous les repos Go dans `.golangci.yml`) ;
- **test** : `go build`, `go vet` et tous les tests unitaires (`go test -race`) ;
- **docker** : construction de l'image Docker, qui relance elle-même les tests.

Le merge dans `main` n'est possible que si ces checks sont verts. Les tests tournent
aussi à chaque `docker build` / `docker compose up --build` : une image ne se construit
pas si un test échoue (`--build-arg SKIP_TESTS=true` pour passer outre en debug).

En local : `make lint`, `make test`, et `make hooks` (une fois) pour que chaque
`git push` lance les mêmes contrôles. Tout est détaillé dans
[docs/PIPELINE.md](docs/PIPELINE.md).

## Docker

The current development Dockerfile uses Air. `make docker-dev` publishes Social
on host port 8090 and listens on 0.0.0.0:8080 inside the container.

No shared compose/network is defined in the inspected Social or Auth repositories.
Inside Docker, localhost refers to the Social container, not Auth on the host.
Set AUTH_JWKS_URL to the address actually reachable in your Docker setup.
AUTH_ISSUER must still match the token's issuer exactly, even if the JWKS
transport address differs. No Auth service hostname is assumed here.

## Structure

- `cmd/api`: HTTP server startup.
- `internal/router`: route registration.
- `internal/handler`: HTTP handlers for health, readiness, and posts.
- `internal/dto`, `internal/model`, `internal/service`, `internal/repository`: post data and creation.
- `internal/repository/implementation`: PostgreSQL post repository.
- `internal/service/implementation`: post service logic.
- `docs`: OpenAPI spec generated by `make swagger` (do not edit by hand) and the
  [Swagger guide](docs/SWAGGER.md).
- `config`: configuration loading and validation.
- `db`: reserved for data access.
- `cmd/migrate`: reserved for migrations; it returns an explicit error until the database is configured.
