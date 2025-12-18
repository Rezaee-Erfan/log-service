# High-Performance Log Service

![Go Version](https://img.shields.io/badge/Go-1.21-blue)
![Docker](https://img.shields.io/badge/Docker-Multi--Stage-blue)

A dual-protocol (REST & gRPC) microservice designed for high-throughput log ingestion. It utilizes an asynchronous worker pool pattern to decouple ingestion from database persistence, ensuring low latency and resilience under load.

## 🏗 Architecture

The system follows **Clean Architecture** principles and the **Standard Go Project Layout**.

```text
HTTP Request  (Port 8080) ──┐
                            ├─> Handler ─> Service (Channel Buffer) ─> Worker Pool ─> Postgres
gRPC Request  (Port 9090) ──┘
```

**Key Features:**
- **Dual Transport:** Serves both JSON/HTTP and Protobuf/gRPC simultaneously.
- **Async Write Buffer:** Uses `chan string` and `sync.WaitGroup` to handle traffic spikes.
- **Graceful Shutdown:** Guarantees zero data loss on SIGTERM by draining the worker queue.
- **Structured Logging:** Observability via Uber's Zap logger.
- **12-Factor Config:** All settings managed via Environment Variables.

---

## 🚀 Getting Started

### Prerequisites
- **Go** 1.21+
- **PostgreSQL** (running locally or in Docker)
- **Make** (optional, for easy commands)
- **Goose** (for migrations): `go install github.com/pressly/goose/v3/cmd/goose@latest`
- **grpcurl** (for gRPC testing): `go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest`

### 1. Database Setup

You must create the database and run migrations before starting the app.

```bash
# 1. Create DB (if not exists)
createdb logs

# 2. Run Migrations
# Replace "user:password" with your local Postgres credentials
goose -dir db/migrations postgres "user=postgres password=postgres dbname=logs sslmode=disable" up
```

### 2. Configuration

The application uses `envconfig`. You can set these in your terminal or a `.env` file.

| Variable | Default | Description |
|----------|---------|-------------|
| `LOGSERVICE_APP_ENV` | `development` | App environment (dev/prod) |
| `LOGSERVICE_HTTP_PORT` | `8080` | Port for REST API |
| `LOGSERVICE_GRPC_PORT` | `9090` | Port for gRPC API |
| `LOGSERVICE_WORKER_COUNT` | `5` | Number of concurrent DB writers |
| `LOGSERVICE_DATABASE_URL` | *(Required)* | Postgres Connection String |

### 3. Running the Service

**Option A: Local Go Run**
```bash
# Linux / Mac
export LOGSERVICE_DATABASE_URL="postgres://postgres:postgres@localhost:5432/logs?sslmode=disable"
go run cmd/server/main.go

# Windows (PowerShell)
$env:LOGSERVICE_DATABASE_URL="postgres://postgres:postgres@localhost:5432/logs?sslmode=disable"
go run cmd/server/main.go
```

**Option B: Docker**
```bash
# Build the image
docker build -t log-service -f deploy/Dockerfile .

# Run container (Assuming you have a DB running on host network)
docker run --net=host -e LOGSERVICE_DATABASE_URL="postgres://postgres:postgres@localhost:5432/logs?sslmode=disable" log-service
```

---

## 🧪 Testing the API

### 1. HTTP REST API
Send a JSON log to the HTTP endpoint.

**Request:**
```bash
curl -i -X POST http://localhost:8080/logs \
  -H "Content-Type: application/json" \
  -d '{"message": "User login successful"}'
```

**Response:**
```json
HTTP/1.1 202 Accepted
{"status": "queued"}
```

### 2. gRPC API
Uses Server Reflection. You do not need the `.proto` file to test.

**List Methods:**
```bash
grpcurl -plaintext localhost:9090 list
# Output: log.v1.LogService
```

**Send Log (Linux/Mac):**
```bash
grpcurl -plaintext -d '{"message": "gRPC log entry"}' localhost:9090 log.v1.LogService/SaveLog
```

**Send Log (Windows PowerShell):**
*Note: Windows requires escaped quotes.*
```powershell
grpcurl -plaintext -d '{\"message\": \"gRPC log entry\"}' localhost:9090 log.v1.LogService/SaveLog
```

---

## 📂 Project Structure

```text
.
├── cmd/server/          # Entrypoint (main.go)
├── internal/
│   ├── config/          # Configuration struct & parsing
│   ├── handler/         # HTTP and gRPC handlers (Interface Adapters)
│   ├── middleware/      # HTTP Middleware (Logging, etc)
│   ├── repository/      # Database Access Layer (Postgres)
│   └── service/         # Business Logic & Worker Pool
├── pkg/api/v1/          # Generated gRPC/Protobuf code
├── db/migrations/       # SQL Migration files (Goose)
├── deploy/              # Dockerfiles
└── Makefile             # Task automation
```

## 🛠 Development Commands

If you change the `.proto` files, regenerate the code:

```bash
# Requires protoc installed
protoc --go_out=. --go-grpc_out=. api/proto/v1/log.proto
```

## 📜 License
MIT