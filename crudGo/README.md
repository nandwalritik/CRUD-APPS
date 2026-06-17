# Go CRUD Application

A simple CRUD REST API built using Go, PostgreSQL, and Docker.

This project implements basic User management operations:

* Create User
* Get User by ID
* Get All Users
* Update User
* Delete User

The purpose of this project is to understand building a backend service in Go using clean separation between handlers, repositories, and database layers.

---

## Tech Stack

* Go
* PostgreSQL
* Docker & Docker Compose
* net/http
* database/sql
* sqlc (type-safe SQL code generation)

---

## Project Structure

```
crudGo/
│
├── main.go
│
├── models/
│   └── user.go
│
├── handlers/
│   └── user_handler.go
│
├── repository/
│   └── user_repository.go
│
├── db/
│   ├── db.go
│   ├── generated/          # sqlc-generated code
│   │   ├── db.go
│   │   ├── models.go
│   │   └── users.sql.go
│   ├── migrations/
│   │   └── 001_init.sql
│   └── queries/
│       └── users.sql
│
├── sqlc.yaml
├── Dockerfile
└── docker-compose.yml
```

---

## Running the Application

### Start application using Docker

Build and start containers:

```bash
docker compose up --build
```

This starts:

* Go API server on port `8080`
* PostgreSQL database on port `5432`

---

## Database Schema

Users table:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL
);
```

---

# API Endpoints

## 1. Create User

### POST `/users`

Request:

```bash
curl -X POST http://localhost:8080/users \
-H "Content-Type: application/json" \
-d '{
    "name":"Ritik",
    "email":"ritik@example.com"
}'
```

Response:

```json
{
    "id":1,
    "name":"Ritik",
    "email":"ritik@example.com"
}
```

---

## 2. Get All Users

### GET `/users`

Request:

```bash
curl http://localhost:8080/users
```

Response:

```json
[
    {
        "id":1,
        "name":"Ritik",
        "email":"ritik@example.com"
    }
]
```

---

## 3. Get User By ID

### GET `/users/{id}`

Example:

```bash
curl http://localhost:8080/users/1
```

Response:

```json
{
    "id":1,
    "name":"Ritik",
    "email":"ritik@example.com"
}
```

---

## 4. Update User

### PUT `/users/{id}`

Request:

```bash
curl -X PUT http://localhost:8080/users/1 \
-H "Content-Type: application/json" \
-d '{
    "name":"Updated Name",
    "email":"updated@example.com"
}'
```

---

## 5. Delete User

### DELETE `/users/{id}`

Request:

```bash
curl -X DELETE http://localhost:8080/users/1
```

---

# Application Flow

```
HTTP Request
      |
      v
Handler Layer
      |
      v
Repository Layer
      |
      v
PostgreSQL Database
```

---

# Key Go Concepts Practiced

* Structs
* Packages
* Interfaces
* Dependency Injection
* Error Handling
* JSON Encoding/Decoding
* HTTP Server
* database/sql + sqlc
* Dockerizing Go Applications

---

# Future Improvements

* Add migrations using golang-migrate
* Add request validation
* Add middleware
* Add authentication
* Add unit tests
* Add repository interfaces
* Add logging
