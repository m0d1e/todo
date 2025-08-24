# 📝 Todo API

A fast, minimalistic, and extensible TODO management service built with Go and PostgreSQL.

---

## 🚀 Tech Stack

| Tool                                                    | Purpose            |
| ------------------------------------------------------- | ------------------ |
| [Go](https://golang.org/)                               | Core language      |
| [PostgreSQL](https://www.postgresql.org/)               | Persistent storage |
| [chi](https://github.com/go-chi/chi)                    | HTTP routing       |
| [pgx](https://github.com/jackc/pgx)                     | PostgreSQL driver  |
| [slog](https://pkg.go.dev/log/slog)                     | Structured logging |
| [cleanenv](https://github.com/ilyakaznacheev/cleanenv)  | Config loader      |
| [godotenv](https://github.com/joho/godotenv)            | `.env` file loader |
| [swaggo](https://github.com/swaggo/swag)                | Swagger generation |

---

## 🧱 Project Structure

```
.
├── cmd/
│   └── todo/              # Application entry point
├── internal/
│   ├── app/               # Application setup
│   ├── config/            # Configuration loader
│   ├── delivery/http/     # HTTP layer
│   │   ├── dto/           # Request/response DTOs
│   │   ├── handlers.go    # HTTP handlers
│   │   ├── mapper.go      # Request/response mapping
│   │   ├── middlewares/   # HTTP middlewares
│   │   └── router.go      # Route definitions
│   ├── domain/            # Business entities and interfaces
│   ├── logger/            # Logging utilities
│   ├── repository/        # Data access layer
│   └── usecase/           # Business logic
├── api/docs/              # Swagger documentation
├── configs/               # Configuration files
├── bin/                   # Compiled binaries
├── Dockerfile             # Docker configuration
├── docker-compose.yml     # Docker Compose setup
├── Makefile               # Build and development commands
├── go.mod / go.sum        # Go modules
└── README.md
```

---

## ⚙️ Getting Started

### 🥉 Prerequisites

* Go 1.23+
* PostgreSQL 12+
* Git

### 🛠 Local Development

```bash
# Clone repository and enter project directory
git clone <repository-url>
cd Todo

# Prepare local configuration
cp configs/config.example.yaml configs/config.yaml
cp configs/.env.example configs/.env

# Set up configs/config.yaml
# Set up configs/.env:
#  - Ensure CONFIG_PATH points to configs/config.yaml (local version)

# Fetch Go dependencies and run the app
make deps
make run
```

### 🐳 Docker Development

```bash
# Clone repository and enter project directory
git clone <repository-url>
cd Todo

# Prepare docker configuration
cp configs/config.docker.example.yaml configs/config.docker.yaml
cp configs/.env.example configs/.env

# Set up configs/.env:
#  - Ensure CONFIG_PATH points to configs/config.docker.yaml (docker version)
# Set up configs/config.docker.yaml:

# Launch services via Docker
make docker-up
```

---

## 📡 API Endpoints

| Method   | Endpoint         | Description              |
| -------- | ---------------- | ------------------------ |
| GET      | `/todos`         | Get all TODO items       |
| GET      | `/todos/{id}`    | Get TODO by ID           |
| POST     | `/todos`         | Create new TODO          |
| PATCH    | `/todos/{id}`    | Update TODO              |
| DELETE   | `/todos/{id}`    | Delete TODO              |

### 📖 API Documentation

Swagger UI available at: `http://localhost:8081/swagger/`

---

## 🛠 Development Commands

```bash
make deps           # Install dependencies
make run            # Run locally
make build          # Build for all platforms
make swagger        # Generate Swagger docs
make docker-up      # Start Docker services
make docker-down    # Stop Docker services
make docker-clean   # Clean Docker volumes
```

---

## 🤝 Contributing

Contributions welcome! Open issues, create pull requests, or suggest improvements.

---

## 🧪 License

This project is licensed under the MIT License. See `LICENSE` file for details.
