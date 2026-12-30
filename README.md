# URL Shortener

A URL Shortener built with Go, PostgreSQL and Redis. This project was developed to explore Go backend development, REST API design, authentication, database transactions, and distributed rate limiting.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend application |
| PostgreSQL | Persistent data storage |
| PgBouncer | Database connection pooling |
| Redis | Rate-limit state storage |
| Redis Lua | Atomic rate-limiting operations |
| JWT | Access-token authentication |
| Bcrypt | Password hashing |
| Docker Compose | Local infrastructure |

## Features

### Authentication
- User registration and login.
- Password hashing using bcrypt.
- JWT-based access-token authentication.
- Refresh token generation and rotation.
- Refresh token revocation on logout.

### URL Management
- Create shortened URLs.
- Generate unique short codes using Base62 encoding.
- Retrieve existing mappings instead of creating duplicate mappings for the same user and URL.
- List URLs belonging to an authenticated user.
- Delete URL mappings.
- Redirect short URLs to their original destinations.

### Rate Limiting
Implemented a Redis-backed Token Bucket rate limiter using Lua scripting.

Features:
- User-based rate limiting for authenticated endpoints.
- IP-based rate limiting for public endpoints.
- Configurable bucket capacity and refill rate.
- Time-based token replenishment.
- Atomic token consumption using Redis Lua scripts.
- Redis key expiration to clean up inactive buckets.

**Token Bucket configuration:**

- Bucket capacity: Configurable.
- Refill rate: Configurable tokens per second.
- Each accepted request consumes one token.
- Requests are rejected with HTTP 429 when no tokens are available.

The entire bucket operation executes atomically in Redis to prevent concurrent requests from consuming the same available token.

## Architecture

The application follows a layered architecture:

```text
Client
  |
  v
HTTP Server (Go)
  |
  v
Middleware
  |-- JWT Authentication
  |-- Token Bucket Rate Limiting
  |
  v
Handlers
  |
  v
Services
  |
  v
Repositories
  |
  v
PostgreSQL
```

Redis is used independently by the rate-limiting middleware to maintain token bucket state.

### Project Structure

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── auth/
│   │   └── jwt.go
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   ├── postgres.go
│   │   └── redis.go
│   ├── middleware/
│   │   ├── auth.go
│   │   └── limit.go
│   ├── url/
│   │   ├── errors.go
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── service.go
│   └── user/
│       ├── errors.go
│       ├── handler.go
│       ├── model.go
│       ├── repository.go
│       └── service.go
├── db/
│   └── scripts/
│       └── create-db.sql
├── docker-compose.yml
├── .env.example
├── go.mod
└── go.sum
```

## Database Design

The application uses three main tables.

### Users

| Column | Type | Description |
|---|---|---|
| id | BIGINT | Primary key |
| email | VARCHAR(255) | Unique email |
| password_hash | VARCHAR | Bcrypt password hash |
| created_at | TIMESTAMPTZ | Creation timestamp |

### URLs

| Column | Type | Description |
|---|---|---|
| id | BIGINT | Primary key |
| user_id | BIGINT | Foreign key to users |
| long_url | TEXT | Original URL |
| short_code | VARCHAR | Unique short code |
| created_at | TIMESTAMPTZ | Creation timestamp |

**Database constraints:**
- `short_code` has a unique constraint.
- `(user_id, long_url)` has a composite unique constraint to prevent duplicate mappings for the same user.
- `user_id` references the users table with cascading deletion.
- An index on `(user_id, id)` supports user-specific URL retrieval.

### Refresh Tokens

| Column | Type | Description |
|---|---|---|
| id | BIGINT | Primary key |
| user_id | BIGINT | User reference |
| token_hash | VARCHAR(64) | SHA-256 token hash |
| expires_at | TIMESTAMPTZ | Expiration timestamp |
| created_at | TIMESTAMPTZ | Creation timestamp |
| revoked_at | TIMESTAMPTZ | Revocation timestamp |

Refresh tokens are stored as hashes rather than plaintext tokens.

## URL Creation Flow

1. Client submits a long URL with a valid access token.
2. Authentication middleware validates the JWT and extracts the user ID.
3. URL validation is performed.
4. The repository checks whether the user already has a mapping for the URL.
5. If an existing mapping is found, it is returned.
6. Otherwise, a database transaction is started.
7. PostgreSQL inserts the URL and returns its generated ID.
8. The application encodes the ID using Base62 to generate the short code.
9. The short code is persisted and the transaction is committed.
10. The shortened URL is returned to the client.

The composite unique constraint protects against concurrent duplicate URL creation.

## API Endpoints

Base URL: `http://localhost:8080`

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| POST | `/auth/register` | No | Register a user |
| POST | `/auth/login` | No | Authenticate a user |
| POST | `/auth/refresh` | No | Refresh access token |
| POST | `/auth/logout` | No | Revoke refresh token |
| POST | `/api/urls` | Bearer JWT | Create a short URL |
| GET | `/api/urls` | Bearer JWT | List user's URLs |
| POST | `/api/delete` | Bearer JWT | Delete a URL mapping |
| GET | `/{shortCode}` | No | Redirect to original URL |

### Example Requests

**Register**

```http
POST /auth/register
Content-Type: application/json
```

```json
{
  "email": "user@example.com",
  "password": "your-password"
}
```

**Login**

```http
POST /auth/login
Content-Type: application/json
```

```json
{
  "email": "user@example.com",
  "password": "your-password"
}
```

The response contains an access token and refresh token.

**Create a short URL**

```http
POST /api/urls
Authorization: Bearer <access_token>
Content-Type: application/json
```

```json
{
  "long_url": "https://example.com/some/long/path"
}
```

**List URLs**

```http
GET /api/urls
Authorization: Bearer <access_token>
```

**Delete a URL**

```http
POST /api/delete
Authorization: Bearer <access_token>
Content-Type: application/json
```

```json
{
  "short_code": "abc123"
}
```

**Redirect**

```http
GET /abc123
```

The server responds with an HTTP redirect to the original URL.

## Running Locally

### Prerequisites

- Go 1.27.5 (as specified in `go.mod`).
- Docker and Docker Compose.
- Git.

### 1. Clone the repository

```bash
git clone https://github.com/AmanShamsheerSheikh/UrlShortener.git

cd UrlShortener
```

### 2. Configure environment variables

Create a `.env` file using the example:

```bash
cp .env.example .env
```

Configure the following values:

```env
# PostgreSQL
POSTGRES_HOST=localhost
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_password
POSTGRES_DB=urlshortener
POSTGRES_PORT=6432
SSL_MODE=disable

# PgBouncer
PGBOUNCER_POOL_MODE=transaction
PGBOUNCER_MAX_CLIENT_CONN=100
PGBOUNCER_DEFAULT_POOL_SIZE=20

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=your_redis_password

# Application
JWT_SECRET=replace_with_a_secure_random_secret
BASE_URL=http://localhost:8080

# Rate Limiting
RATE_LIMIT_CAPACITY=10
RATE_LIMIT_REFILL_RATE=0.2
```

Use strong secrets and never commit `.env` to Git.

### 3. Start infrastructure

```bash
docker compose up -d
```

This starts:

- PostgreSQL
- PgBouncer
- Pgweb
- Redis

### 4. Install Go dependencies

```bash
go mod download
```

### 5. Run the application

```bash
go run ./cmd/api
```

The server starts on:

```text
http://localhost:8080
```

## Rate Limiting Design

The Token Bucket algorithm maintains two values per rate-limit identity:

- Available tokens.
- Last refill timestamp.

For every incoming request:

1. Retrieve the bucket state from Redis.
2. Calculate elapsed time since the previous refill.
3. Replenish tokens based on the configured refill rate.
4. Ensure the bucket does not exceed its capacity.
5. Consume one token if available.
6. Reject the request otherwise.
7. Persist the updated state.

The refill calculation is:

\[
T_{new} = \min(C,\ T_{old} + \Delta t \times R)
\]

Where:

- \(C\) is bucket capacity.
- \(T_{old}\) is the previously available token count.
- \(\Delta t\) is elapsed time in seconds.
- \(R\) is the refill rate.

Redis Lua scripting ensures that the entire operation is atomic, making the implementation suitable for multiple application instances sharing Redis.

## Design Documentation

Additional design documentation and flow diagrams are available in the `Docs/` directory:

- `architecture.md` – Functional requirements, non-functional requirements, database schema and application flows.
- `architectureDiagram.drawio` – Architecture diagram.
- `UrlCreationFlow.png` – URL creation flow.
- `UrlFetchFlow.png` – URL retrieval flow.

## Scope and Future Improvements

The project focuses on learning Go backend development and implementing core backend engineering concepts.

Potential future improvements:

- URL destination updates.
- Cursor-based pagination.
- Automated unit and integration tests.
- More detailed rate-limit response headers.
- Improved observability and metrics.
- Redis caching for frequently accessed URL mappings.
- URL access analytics.

## Learning Objectives

This project provided practical experience with:

- Go syntax, interfaces, packages and middleware.
- REST API development using Go's HTTP server.
- PostgreSQL queries, transactions and constraints.
- Database connection pooling with PgBouncer.
- JWT authentication and refresh token rotation.
- Redis data structures and Lua scripting.
- Token Bucket rate limiting.
- Atomic operations and concurrency considerations.
- Docker-based local development.

---

**Author:** Aman Shamsheer Sheikh

**Repository:** https://github.com/AmanShamsheerSheikh/UrlShortener