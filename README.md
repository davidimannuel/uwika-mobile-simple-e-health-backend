# Simple E-Health Registration

A simple clinic registration system built with Go following Domain-Driven Design (DDD) architecture.

## Features

### Mobile API
- List doctors
- List polyclinics

### Web Application
- Display list of registrations

## Prerequisites

- Go 1.25 or higher
- Docker and Docker Compose
- Make (optional, for running migrations)

## Getting Started

### 1. Clone the repository

```bash
git clone <repository-url>
cd simple-e-health-registration
```

### 2. Start services with Docker Compose

```bash
docker-compose up -d
```

This will start:
- PostgreSQL database on port 5432
- Database migrations (runs automatically)
- API server on port 8080
- Web server on port 8081

**Note:** Migrations run automatically when containers start. The API service waits for migrations to complete before starting.

### 3. Run the API server (for local development without Docker)

```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

### 4. Run the web server (for local development without Docker)

In a separate terminal:

```bash
go run cmd/web/main.go
```

The web application will be available at `http://localhost:8081`

## API Endpoints

### Mobile API

- `GET /api/mobile/doctors` - List all doctors
- `GET /api/mobile/polyclinics` - List all polyclinics
- `GET /api/mobile/registrations` - List all registrations
- `POST /api/mobile/registrations` - Create a new registration

### Web API

- `GET /api/web/registrations` - List all registrations (JSON)

## Testing API Endpoints with cURL

### List Doctors

```bash
curl -X GET http://localhost:8080/api/mobile/doctors
```

Example response:
```json
[
  {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Dr. John Doe"
  },
  {
    "id": "123e4567-e89b-12d3-a456-426614174001",
    "name": "Dr. Jane Doe"
  },
  {
    "id": "123e4567-e89b-12d3-a456-426614174002",
    "name": "Dr. Jim Beam"
  }
]
```

### List Polyclinics

```bash
curl -X GET http://localhost:8080/api/mobile/polyclinics
```

Example response:
```json
[
  {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Poli Umum"
  },
  {
    "id": "123e4567-e89b-12d3-a456-426614174001",
    "name": "Poli Gigi"
  },
  {
    "id": "123e4567-e89b-12d3-a456-426614174002",
    "name": "Poli Kandungan"
  }
]
```

### List Registrations (Mobile API)

```bash
curl -X GET http://localhost:8080/api/mobile/registrations
```

Example response:
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "number": "REG-001",
    "patient_name": "John Doe",
    "status": "pending",
    "polyclinic": "Poli Umum",
    "doctor_name": "Dr. John Doe",
    "arrival_time": "2024-01-15T10:00:00Z",
    "created_at": "2024-01-15T09:00:00Z",
    "updated_at": "2024-01-15T09:00:00Z"
  }
]
```

### List Registrations (Web API)

```bash
curl -X GET http://localhost:8080/api/web/registrations
```

Example response:
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "number": "REG-001",
    "patient_name": "John Doe",
    "status": "pending",
    "polyclinic": "Poli Umum",
    "doctor_name": "Dr. John Doe",
    "arrival_time": "2024-01-15T10:00:00Z",
    "created_at": "2024-01-15T09:00:00Z",
    "updated_at": "2024-01-15T09:00:00Z"
  }
]
```

### Create Registration

```bash
curl -X POST http://localhost:8080/api/mobile/registrations \
  -H "Content-Type: application/json" \
  -d '{
    "number": "REG-002",
    "patient_name": "Jane Smith",
    "status": "pending",
    "polyclinic": "Poli Gigi",
    "doctor_name": "Dr. Jane Doe",
    "arrival_time": "2024-01-16T14:30:00Z"
  }'
```

Example response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "number": "REG-002",
  "patient_name": "Jane Smith",
  "status": "pending",
  "polyclinic": "Poli Gigi",
  "doctor_name": "Dr. Jane Doe",
  "arrival_time": "2024-01-16T14:30:00Z",
  "created_at": "2024-01-16T10:00:00Z",
  "updated_at": "2024-01-16T10:00:00Z"
}
```

**Note:** The `status` field is optional and defaults to `"pending"` if not provided.

### Pretty Print JSON Response

To format the JSON response for better readability, use `jq`:

```bash
curl -X GET http://localhost:8080/api/mobile/doctors | jq
```

Or use Python:
```bash
curl -X GET http://localhost:8080/api/mobile/doctors | python -m json.tool
```

## Web Application

Access the web interface at `http://localhost:8081` to view the list of registrations.

## Development

### Project Structure

```
.
├── cmd/
│   ├── api/          # API server entry point
│   └── web/          # Web server entry point
├── internal/
│   ├── domain/       # Domain layer (models, repository interfaces)
│   ├── application/  # Application layer (services/use cases)
│   └── infrastructure/ # Infrastructure layer (repositories, HTTP handlers)
├── pkg/              # Shared packages
├── dbscript/         # Database migrations
└── docker-compose.yaml
```

### Environment Variables

The API server uses the following environment variables (with defaults):

- `DB_USER` (default: `postgres`)
- `DB_PASSWORD` (default: `s3cret`)
- `DB_HOST` (default: `localhost`)
- `DB_PORT` (default: `5432`)
- `DB_NAME` (default: `e_health`)
- `PORT` (default: `8080`)

The web server uses:

- `API_URL` (default: `http://localhost:8080`)
- `PORT` (default: `8081`)

### Building

Build the API server:
```bash
go build -o bin/api ./cmd/api
```

Build the web server:
```bash
go build -o bin/web ./cmd/web
```

### Docker

Build and run all services (PostgreSQL, API, and Web) with Docker Compose:
```bash
docker-compose up --build
```

This will start:
- PostgreSQL database on port 5432
- API server on port 8080
- Web server on port 8081

Access the services:
- API: `http://localhost:8080`
- Web: `http://localhost:8081`

## Database

The application uses PostgreSQL. The database schema is managed through migrations in `dbscript/migrations/`.

### Migrations

Migrations run automatically when using Docker Compose. For manual migration:

- Run migrations: `make migrate-up`
- Rollback migrations: `make migrate-down`

Or using Docker:
```bash
docker-compose run --rm migrate migrate -path /migrations -database postgres://postgres:s3cret@postgres:5432/e_health?sslmode=disable up
```

## License

MIT

# uwika-mobile-simple-e-health-backend
