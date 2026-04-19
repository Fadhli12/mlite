# mLITE Go API

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**mLITE API** is a lightweight, high-performance RESTful API server written in Go for health information system (SIM Kesehatan). It provides endpoints for patient management, registration, clinical workflows, laboratory, radiology, pharmacy, and BPJS integration.

This is the Go-based API backend for the [mLITE](https://github.com/basoro/mlite) PHP framework.

---

## Features

- **Patient Management**: Full CRUD operations for patient records
- **Registration System**: Patient registration and visit tracking
- **Clinical Workflows**: SOAP notes, diagnoses, procedures
- **Pharmacy**: Medication management and dosing rules
- **Laboratory**: Lab request and result management
- **Radiology**: Radiology request and result tracking
- **Inpatient Management**: Ward and room management, patient admission
- **Billing**: Patient billing and payment tracking
- **BPJS Integration**: SEP, referrals, PRB
- **WebSocket Support**: Real-time updates
- **Modular Architecture**: Plugin-based module system
- **Dual Database Support**: MySQL and SQLite
- **JWT Authentication**: Secure token-based auth
- **Audit Logging**: Complete activity tracking

---

## Quick Start

### Prerequisites

- Go 1.21 or higher
- MySQL 8.0+ / MariaDB 10.5+ OR SQLite 3.x
- Make (optional, for using Makefile)

### Installation

```bash
# Clone the repository
git clone https://github.com/basoro/mlite.git
cd mlite/mlite-api

# Install dependencies
go mod download

# Copy environment file
cp .env.example .env
# Edit .env with your configuration
```

### Database Setup

#### MySQL

```sql
-- Create database
CREATE DATABASE mlite_dev CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Create user
GRANT ALL PRIVILEGES ON mlite_dev.* TO 'mlite'@'localhost' IDENTIFIED BY 'secure_password';
FLUSH PRIVILEGES;
```

```bash
# Run migrations
make migrate-up
```

#### SQLite

```bash
# Set driver in .env
DBDRIVER=sqlite
SQLITE_PATH=./data/mlite.sdb

# Run migrations
make migrate-up
```

### Running the Server

```bash
# Development mode
make run

# Or directly
go run ./cmd/api/main.go

# Build binary
make build
./bin/mlite-api
```

The server will start on `http://localhost:8080`.

### Verify Installation

```bash
curl http://localhost:8080/health
# Expected: {"status":"ok","version":"1.0.0"}
```

---

## Configuration

Configuration is loaded from environment variables with `MLITE_` prefix.

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `MLITE_DBDRIVER` | Database driver (`mysql` or `sqlite`) | `mysql` |
| `MLITE_MYSQLHOST` | MySQL host | `localhost` |
| `MLITE_MYSQLUSER` | MySQL username | `root` |
| `MLITE_MYSQLPASSWORD` | MySQL password | `""` |
| `MLITE_MYSQLDATABASE` | MySQL database name | `mlite_dev` |
| `MLITE_MYSQLPORT` | MySQL port | `3306` |
| `MLITE_SQLITE_PATH` | SQLite database path | `./data/mlite.sdb` |
| `MLITE_SERVER_HOST` | Server bind address | `0.0.0.0` |
| `MLITE_SERVER_PORT` | Server port | `8080` |
| `MLITE_SERVER_MODE` | Gin mode (`debug` or `release`) | `debug` |
| `MLITE_JWT_SECRET` | JWT signing secret (**CHANGE IN PRODUCTION!**) | `change_me` |
| `MLITE_JWT_EXPIRY_HOURS` | Token expiry duration | `24` |
| `MLITE_LOG_LEVEL` | Log level (`debug`, `info`, `warn`, `error`) | `info` |
| `MLITE_LOG_FORMAT` | Log format (`json` or `console`) | `json` |
| `MLITE_CORS_ALLOWED_ORIGINS` | Comma-separated CORS origins | `http://localhost:3000` |
| `MLITE_UPLOAD_DIR` | Upload directory path | `./uploads` |

---

## API Documentation

### Authentication

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin"}'

# Response
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 86400,
  "token_type": "Bearer"
}
```

### Protected Endpoints

Include `Authorization: Bearer <token>` header:

```bash
# Get patients
curl http://localhost:8080/api/v1/patients \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# Create patient
curl -X POST http://localhost:8080/api/v1/patients \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "nm_pasien": "John Doe",
    "jk": "L",
    "tgl_lahir": "1990-01-15",
    "alamat": "Jl. Sudirman No. 123"
  }'
```

### Key Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/ready` | GET | Readiness probe |
| `/live` | GET | Liveness probe |
| `/api/v1/auth/login` | POST | User login |
| `/api/v1/auth/refresh` | POST | Refresh token |
| `/api/v1/auth/me` | GET | Current user profile |
| `/api/v1/patients` | GET, POST | Patient list, create |
| `/api/v1/patients/:id` | GET, PUT, DELETE | Patient CRUD |
| `/api/v1/registrations` | GET, POST | Registration list, create |
| `/api/v1/outpatients` | GET, POST | Outpatient SOAP notes |
| `/api/v1/medications` | GET, POST | Medication management |
| `/api/v1/lab/requests` | GET, POST | Lab requests |
| `/api/v1/radiology/requests` | GET, POST | Radiology requests |
| `/api/v1/dashboard/stats` | GET | Dashboard statistics |

See [docs/openapi.yaml](docs/openapi.yaml) for complete API specification.

---

## Project Structure

```
mlite-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── database/                # Database connection
│   ├── handler/                 # HTTP handlers
│   ├── middleware/              # HTTP middleware
│   ├── model/                   # Data models
│   ├── modules/                 # Plugin modules (vclaim, jkn, etc.)
│   ├── repository/              # Data access layer
│   ├── router/                  # Route definitions
│   ├── service/                 # Business logic
│   ├── util/                    # Utilities
│   └── websocket/               # WebSocket support
├── migrations/                  # Database migrations
├── pkg/
│   ├── logger/                  # Logging utilities
│   └── util/                    # Response utilities
├── docker/
│   ├── Dockerfile               # Docker build file
│   └── docker-compose.yml       # Docker Compose config
├── k8s/                         # Kubernetes manifests
├── docs/                        # Documentation
├── tests/                        # Test suites
├── go.mod                       # Module definition
├── go.sum                       # Dependency checksums
├── Makefile                     # Build automation
└── README.md                    # This file
```

---

## Development

### Running Tests

```bash
# Run all tests
make test

# Run specific test
go test -v ./internal/service/... -run TestPatientService

# Run with coverage
go test -cover ./...
```

### Database Migrations

```bash
# Create new migration
migrate create -ext sql -dir migrations -seq add_patient_table

# Apply migrations
make migrate-up

# Rollback last migration
make migrate-down

# View migration status
migrate -path migrations -database "mysql://..." version
```

### Code Quality

```bash
# Run linter
make lint

# Format code
go fmt ./...

# Vet
go vet ./...
```

---

## Deployment

### Docker

```bash
# Build image
docker build -t mlite-api:latest -f docker/Dockerfile .

# Run container
docker run -d \
  --name mlite-api \
  -p 8080:8080 \
  --env-file .env \
  mlite-api:latest
```

### Kubernetes

```bash
# Deploy to Kubernetes
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml  # EDIT FIRST!
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/ingress.yaml
```

See [docs/deployment.md](docs/deployment.md) for detailed deployment guide.

---

## Security

### Production Checklist

- [ ] Change default `JWT_SECRET` to a secure random string
- [ ] Use strong database passwords
- [ ] Enable HTTPS/TLS
- [ ] Configure proper CORS origins
- [ ] Set `MLITE_SERVER_MODE=release`
- [ ] Use secrets management (Vault, Sealed Secrets)
- [ ] Enable network policies
- [ ] Regular security audits

### Security Features

- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: bcrypt for password storage
- **SQL Injection Prevention**: Parameterized queries via GORM
- **CORS Protection**: Configurable CORS policies
- **Non-root Container**: Docker containers run as non-root user
- **Health Checks**: Kubernetes liveness/readiness probes

---

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Commit Convention

Follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` - New features
- `fix:` - Bug fixes
- `docs:` - Documentation
- `test:` - Tests
- `refactor:` - Refactoring
- `chore:` - Maintenance

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## Support

- **Documentation**: [docs/deployment.md](docs/deployment.md)
- **API Spec**: [docs/openapi.yaml](docs/openapi.yaml)
- **Issues**: [GitHub Issues](https://github.com/basoro/mlite/issues)
- **Website**: https://mlite.id

---

## Acknowledgments

- [Gin Web Framework](https://gin-gonic.com/)
- [GORM](https://gorm.io/)
- [JWT-Go](https://github.com/golang-jwt/jwt)
- [Zerolog](https://github.com/rs/zerolog)

---

**Built with ❤️ for healthcare providers**