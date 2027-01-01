# Go Tickets Server

A HTTP API server built with Go. It connects to a PostgreSQL database and provides user authentication and user and event management APIs.

## Technologies

| Technology | Package / driver | How it is used in this project |
|---|---|---|
| **Go** | Go language and standard library | Implements the application, starts it from `cmd/main.go`, and provides standard HTTP status codes and other utilities. |
| **Echo v5** | `github.com/labstack/echo/v5` | Runs the HTTP server, registers routes, binds JSON request bodies, validates requests through the configured validator, and writes JSON responses. |
| **PostgreSQL** | PostgreSQL database | Stores user, event, and booking records persistently. The application connects using the `DSN` setting. |
| **GORM** | `gorm.io/gorm` | Maps the `User`, `Event`, and `Booking` models to database records, performs data operations, and runs startup schema migrations with `AutoMigrate`. |
| **PostgreSQL driver** | `gorm.io/driver/postgres` | Allows GORM to communicate with PostgreSQL. |
| **go-playground/validator** | `github.com/go-playground/validator/v10` | Checks request struct validation tags, such as required fields, email format, and minimum lengths. |
| **bcrypt** | `golang.org/x/crypto/bcrypt` | Hashes user passwords before they are stored. API responses use a DTO that omits the password and its hash. |
| **JWT** | `github.com/golang-jwt/jwt/v5` | Generates signed HS256 tokens for successful login responses. Tokens expire after 24 hours. |
| **godotenv** | `github.com/joho/godotenv` | Loads local configuration values, including `PORT`, `DSN`, and `JWT_SECRET_KEY`, from the `.env` file. |

These are the technologies currently wired into the codebase. Booking creation reserves available event tickets and requires a JWT.

## Folder structure

```text
.
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   └── db.go
│   ├── event/
│   │   ├── dto/
│   │   │   ├── request.go
│   │   │   └── response.go
│   │   ├── entity.go
│   │   ├── handler.go
│   │   ├── register.go
│   │   ├── repository.go
│   │   └── service.go
│   ├── httpresponse/
│   │   └── error.go
│   ├── server/
│   │   └── http.go
│   └── user/
│       ├── dto/
│       │   ├── request.go
│       │   └── response.go
│       ├── entitiy.go
│       ├── handler.go
│       ├── register.go
│       ├── repository.go
│       └── service.go
├── .env
├── .gitignore
├── go.mod
└── go.sum
```

## Folder and file responsibilities

### `cmd/`

- **`cmd/main.go`** — The application entry point. It loads the configuration, connects to the database, and starts the HTTP server.

### `internal/config/`

- **`internal/config/config.go`** — Loads `PORT`, `DSN`, and `JWT_SECRET_KEY` from the `.env` file and creates a `Config`. The application exits if the JWT secret is missing or shorter than 32 bytes.
- **`internal/config/db.go`** — Opens a database connection using GORM and the PostgreSQL driver.

### `internal/server/`

- **`internal/server/http.go`** — Creates and configures the Echo server, adds request logging and recovery middleware, sets up the validator, registers the user, event, and booking routes, and synchronizes their schemas using GORM `AutoMigrate` before starting the server.

### `internal/httpresponse/`

- **`internal/httpresponse/error.go`** — Defines the common JSON shape for API errors: `code`, `message`, and optional `details`.

### `internal/user/`

This package contains the HTTP handlers, business logic, and database access for the user feature.

- **`internal/user/entitiy.go`** — Defines the GORM `User` model and a method for hashing passwords with bcrypt. The model also includes GORM's ID, timestamp, and soft-delete fields.
- **`internal/user/register.go`** — Wires together the repository, service, and handler, then registers user routes under `/api/v1`.
- **`internal/user/handler.go`** — Receives HTTP requests, validates request bodies and path parameters, calls the service, and returns the appropriate HTTP status and JSON response.
- **`internal/user/service.go`** — Contains the business logic for creating, finding, and authenticating users. It hashes passwords, checks duplicate email/phone values, and generates a JWT after successful login. The response DTO does not include the password.
- **`internal/user/repository.go`** — Performs database operations through GORM: creating a user and looking one up by ID. The `Repository` interface keeps the service independent of the GORM implementation.
- **`internal/user/dto/request.go`** — Defines the request fields and validation rules for creating a user.
- **`internal/user/dto/response.go`** — Defines the user fields returned by the API.

### `internal/event/`

This package contains the event model, HTTP handlers, business logic, and database access.

- **`internal/event/entity.go`** — Defines the GORM `Event` model and converts events to response DTOs.
- **`internal/event/register.go`** — Wires the event repository, service, and handler, then registers event routes under `/api/v1`.
- **`internal/event/handler.go`** — Handles event requests, validates input, and returns JSON responses and errors.
- **`internal/event/service.go`** — Creates, retrieves, updates, and deletes events.
- **`internal/event/repository.go`** — Performs event database operations through GORM. Events use GORM soft deletion.
- **`internal/event/dto/request.go`** — Defines event creation and partial-update requests and their validation rules.
- **`internal/event/dto/response.go`** — Defines the event fields returned by the API.

### Root files

- **`go.mod`** — Defines the Go module and its direct and indirect dependencies.
- **`go.sum`** — Stores checksums for dependency versions.
- **`.env`** — A place for local configuration. It may contain a private DSN or credentials; do not commit it to version control.
- **`.gitignore`** — Specifies file patterns that Git should ignore.

## Request flow

Requests to the user and event APIs generally follow this flow:

```text
HTTP request
    → Echo route (`register.go`)
    → Handler (`handler.go`)
    → Service (`service.go`)
    → Repository (`repository.go`)
    → PostgreSQL via GORM
```

Services convert database models into response DTOs. User password hashes are not exposed in API responses.

## Running the server

### Requirements

- Go — a release compatible with the version specified in `go.mod`
- A running PostgreSQL server and a database

### Environment configuration

Create a `.env` file in the project root:

```dotenv
PORT=8080
JWT_SECRET=<output of openssl rand -hex 32>
DSN=host=localhost user=postgres password=your_password dbname=gotickets port=5432 sslmode=disable
```

`PORT`, `DSN`, and `JWT_SECRET` are required. Generate the secret with `openssl rand -hex 32`; update `DSN` to match your PostgreSQL connection. Keep the JWT secret and database credentials private, and do not commit `.env`.

### Start the server

From the project root, run:

```bash
go run ./cmd
```

The server listens on the port specified by `PORT`. On startup, it connects to the database and runs the `User` and `Event` schema migrations.

## API

Base path: `/api/v1`

### `POST /api/v1/auth/register`

Creates a new user.

Request body:

```json
{
  "name": "Amina",
  "email": "amina@example.com",
  "phone": "01712345678",
  "password": "example-password"
}
```

Validation rules:

- `name` is required.
- `email` is required and must be a valid email address.
- `phone` is required and must be at least 11 characters long.
- `password` is required and must be at least 8 characters long.

On success, the API returns the user response with a `201 Created` status. The password is stored as a bcrypt hash and is not included in the response. A `409 Conflict` response is returned when the email or phone number is already registered.

### `POST /api/v1/auth/login`

Authenticates a user by email and password.

Request body:

```json
{
  "email": "amina@example.com",
  "password": "example-password"
}
```

On success, the API returns `200 OK` with the user details and a signed JWT in the `token` field:

```json
{
  "id": 1,
  "name": "Amina",
  "email": "amina@example.com",
  "phone": "01712345678",
  "token": "<jwt>",
  "created_at": "2026-12-13T10:00:00Z"
}
```

The token expires after 24 hours. Invalid credentials return `401 Unauthorized`.

### `GET /api/v1/user/:id`

Retrieves a user by the `id` path parameter.

Example:

```bash
curl http://localhost:8080/api/v1/user/1
```

The compatibility alias `GET /api/v1/auth/user/:id` is also supported.

Successful response (`200 OK`):

```json
{
  "id": 1,
  "name": "Amina",
  "email": "amina@example.com",
  "phone": "01712345678",
  "created_at": "2026-12-13T10:00:00Z"
}
```

An invalid or zero ID returns `400 Bad Request`. If no user exists for the ID, the API returns `404 Not Found`. Other database errors return `500 Internal Server Error`. Passwords and password hashes are not included in the response.

### `PATCH /api/v1/user/:id`

Updates a user's name, email, and phone number. The current password is required to confirm the change.

Request body:

```json
{
  "name": "Amina Rahman",
  "email": "amina.rahman@example.com",
  "phone": "01712345678",
  "current_password": "example-password"
}
```

On success, the API returns the updated user with `200 OK`. An invalid ID or request returns `400 Bad Request`, a missing user returns `404 Not Found`, an incorrect current password returns `401 Unauthorized`, and an email or phone number already in use returns `409 Conflict`. Passwords and password hashes are not included in the response.

### `POST /api/v1/events`

Creates an event.

Request body:

```json
{
  "title": "Live Music Night",
  "description": "An evening of live music",
  "location": "Dhaka",
  "starts_at": "2027-01-15T18:30:00Z",
  "total_tickets": 100,
  "price": 500
}
```

`title`, `location`, `starts_at`, and `total_tickets` are required. The title must be 2 to 150 characters, the description can be up to 1000 characters, `total_tickets` must be greater than zero, and `price` must be zero or greater. `available_tickets` is initialized from `total_tickets`.

On success, the API returns the created event with `201 Created`.

### `GET /api/v1/events`

Returns all events with `200 OK`. If there are no events, the response is an empty JSON array.

### `GET /api/v1/events/:id`

Returns the event with the requested ID and `200 OK`. An invalid or zero ID returns `400 Bad Request`; an event that does not exist returns `404 Not Found`.

### `PATCH /api/v1/events/:id`

Partially updates an event. Send any of `title`, `description`, `location`, `starts_at`, or `price`; omitted fields remain unchanged. `price` can be set to zero, and `description` can be set to an empty string.

Example request body:

```json
{
  "title": "Live Music Night: Updated",
  "price": 0
}
```

On success, the API returns the updated event with `200 OK`. An invalid ID or request returns `400 Bad Request`; an event that does not exist returns `404 Not Found`.

### `DELETE /api/v1/events/:id`

Soft-deletes the event with the requested ID. Success returns `204 No Content`. An invalid or zero ID returns `400 Bad Request`; an event that does not exist returns `404 Not Found`.

### `POST /api/v1/bookings`

Creates a booking for the authenticated user. Send the JWT in the `Authorization: Bearer <token>` header.

Request body:

```json
{
  "event_id": 1,
  "quantity": 2
}
```

Both fields are required, and `quantity` must be greater than zero. On success, the API returns the booking with `201 Created`. An unavailable event returns `404 Not Found`; insufficient tickets return `409 Conflict`.

### `GET /api/v1/bookings`

Returns bookings belonging to the authenticated user. Send the JWT in the `Authorization: Bearer <token>` header. The response is an array of booking objects; if the user has no bookings, it is an empty array.

Example response:

```json
[
  {
    "id": 1,
    "user_id": 1,
    "event_id": 1,
    "quantity": 2,
    "total_price": 1000,
    "status": "confirmed",
    "booking_code": "GT-<booking-code>",
    "created_at": "2027-01-01 10:00:00 +0000 UTC"
  }
]
```

### `GET /api/v1/bookings/all`

Lists bookings across all users. This endpoint requires a valid JWT, but does not require an admin account. It accepts optional `page` and `limit` query parameters, defaulting to page 1 and 10 records per page; `limit` cannot exceed 100. Any authenticated user can see all returned user IDs and booking codes.

Example: `GET /api/v1/bookings/all?page=1&limit=10`

The response includes the results and pagination metadata:

```json
{
  "data": [],
  "page": 1,
  "limit": 10,
  "total": 0
}
```

### `GET /api/v1/bookings/:id`

Returns the requested booking if it belongs to the authenticated user. Send the JWT in the `Authorization: Bearer <token>` header. An invalid ID returns `400 Bad Request`; a booking that does not exist or belongs to another user returns `404 Not Found`.

### `DELETE /api/v1/bookings/:id`

Cancels the authenticated user's booking and makes its tickets available again. Send the JWT in the `Authorization: Bearer <token>` header. Success returns `204 No Content`; an invalid ID returns `400 Bad Request`, and a booking that does not exist or belongs to another user returns `404 Not Found`. Repeating the request for an already-cancelled booking also returns `204` without releasing tickets twice.

### Error format

API errors use the following JSON shape:

```json
{
  "code": 404,
  "message": "User not found"
}
```

### `GET /`

Returns a greeting message with a `200 OK` status when the server is running.

## Tests

Run tests for all Go packages with:

```bash
go test ./...
```
