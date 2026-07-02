# REST API with GoLang

A simple REST API for managing students, built with Go and SQLite.

## Features

- Create a student
- Get a student by ID
- Get the full student list
- Update a student by ID
- Delete a student by ID
- JSON request and response handling
- Input validation with `go-playground/validator`
- SQLite storage using `modernc.org/sqlite`

## Tech Stack

- Go
- net/http
- SQLite
- `cleanenv` for config loading
- `validator` for request validation

## Project Structure

```text
cmd/students-api      Application entry point
config                App configuration
internal/config       Config loader
internal/http         HTTP handlers
internal/storage      Storage interface and implementations
internal/types        Data models
internal/utils        Shared helpers
storage               SQLite database file
```

## Prerequisites

- Go 1.26 or later
- No external database server is required; SQLite is used locally

## Configuration

The app uses `config/local.yaml` by default for local development.

Example:

```yaml
env: "dev"
storage_path: "storage/storage.db"
http_server:
  address: "localhost:8082"
```

## Run the API

```bash
go run cmd/students-api/main.go -config config/local.yaml
```

The server will start on `http://localhost:8082`.

## API Endpoints

### Create a student

`POST /api/students`

Request body:

```json
{
  "name": "Alice",
  "email": "alice@example.com",
  "age": 21
}
```

Response:

```json
{
  "id": 1
}
```

### Get a student by ID

`GET /api/students/{id}`

### Get all students

`GET /api/students`

### Update a student

`PUT /api/students/{id}`

Request body:

```json
{
  "name": "Alice Updated",
  "email": "alice.updated@example.com",
  "age": 22
}
```

### Delete a student

`DELETE /api/students/{id}`

## Example Postman Testing

Set the request header:

```text
Content-Type: application/json
```

Then test the API with the endpoints above using `http://localhost:8082` as the base URL.

