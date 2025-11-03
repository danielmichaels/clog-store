# clog-store

A daemon application that subscribes to NATS messages published by `clog` and stores them in a SQLite database for later analysis and querying.

## Features

- **CLI-First**: Comprehensive command-line interface with fisk
- **NATS Context Support**: Automatically uses your NATS context configuration
- **NATS Integration**: Subscribes to `claude.>` wildcard to capture all Claude events
- **SQLite Storage**: Efficient storage with WAL mode for better concurrency
- **Type-Safe Database**: Uses [sqlc](https://sqlc.dev/) for type-safe SQL queries
- **Multiple Auth Methods**: Credentials file, NKey, username/password, token, or NATS context
- **Auto-Reconnect**: Automatically reconnects to NATS if connection drops
- **Graceful Shutdown**: Handles SIGTERM/SIGINT signals cleanly
- **Health Checks**: HTTP endpoint at `/healthz` for monitoring
- **Pure Go**: Uses [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (no CGO required)
- **Docker Ready**: Multi-stage Dockerfile for minimal production images
- **Litestream Integration**: Automatic SQLite backups to Backblaze B2 with point-in-time recovery
- **Production Ready**: Published to ghcr.io with multi-arch support (amd64/arm64)

## Quick Start

### Using Docker Compose

The fastest way to get started:

```bash
# Start both NATS and clog-store
docker-compose up -d

# View logs
docker-compose logs -f clog-store

# Check health
curl http://localhost:7070/healthz

# Stop services
docker-compose down
```

### Local Development

```bash
# Install task runner (if not already installed)
brew install go-task/tap/go-task  # macOS
# or
go install github.com/go-task/task/v3/cmd/task@latest

# Install development tools
task install-tools

# Build the application
task build

# Run with NATS context (default - uses your current nats context)
./clog-store --db-path=./data/clog.db --verbose

# Run with explicit connection
./clog-store --no-context --nats-url=nats://localhost:4222 --db-path=./data/clog.db

# Run with credentials file
./clog-store --creds=/path/to/creds.file --db-path=./data/clog.db

# Show help
./clog-store --help

# Show version
./clog-store version
```

## Configuration

Configuration priority (highest to lowest):
1. **CLI flags** - Explicitly provided command-line arguments
2. **NATS context** - Current NATS context (if `--no-context` not used)
3. **Environment variables** - Traditional env var configuration
4. **Defaults** - Built-in default values

### CLI Flags

**NATS Connection:**
```
  -s, --nats-url=URL         NATS server URL
      --creds=FILE           NATS credentials file path
      --nkey=SEED            NATS NKey seed
  -u, --username=USER        NATS username
  -p, --password=PASS        NATS password
      --token=TOKEN          NATS token
      --context              Use NATS context for connection (default: true)
      --no-context           Disable NATS context, use explicit connection settings
```

**Database:**
```
  -d, --db-path=PATH         SQLite database file path (default: ./data/clog.db)
```

**Server:**
```
      --health-port=PORT     Health check HTTP server port (default: 7070)
  -v, --verbose              Enable verbose logging
```

**Other:**
```
      --version              Show version information
      --help                 Show help
```

### Environment Variables

Environment variables serve as fallback when CLI flags are not provided:

| Variable | Description | Default |
|----------|-------------|---------|
| `NATS_URL` | NATS server URL | `nats://localhost:4222` |
| `NATS_CREDS` | Path to credentials file | - |
| `NATS_NKEY` | NKey seed | - |
| `NATS_USERNAME` | Username for authentication | - |
| `NATS_PASSWORD` | Password for authentication | - |
| `NATS_TOKEN` | Token authentication | - |
| `NATS_JWT` / `NATS_SEED` | Decentralized auth | - |
| `DB_PATH` | SQLite database file path | `./data/clog.db` |
| `HEALTH_PORT` | Health check HTTP port | `7070` |
| `VERBOSE` | Enable verbose logging | `false` |

### Example Usage

**Using NATS context (recommended):**
```bash
# Configure your NATS context once
nats context save mycontext --server=nats://demo.nats.io:4222 --creds=/path/to/creds.file
nats context select mycontext

# Run clog-store (automatically uses context)
clog-store --db-path=./data/clog.db
```

**Using CLI flags:**
```bash
# With credentials file
clog-store --creds=/etc/nats/creds.file --db-path=./data/clog.db

# With username/password
clog-store --nats-url=nats://localhost:4222 -u admin -p secret --db-path=./data/clog.db

# Disable context, use env vars
export NATS_URL=nats://localhost:4222
export NATS_TOKEN=my-token
clog-store --no-context --db-path=./data/clog.db
```

**Using environment variables:**
```bash
# Copy example file
cp .env.example .env

# Edit .env with your settings, then run
clog-store --no-context
```

## Architecture

```
┌──────────┐                  ┌──────────────┐                  ┌──────────────┐
│   clog   │ ──── NATS ────> │  clog-store  │ ───── SQLite ──> │  events.db   │
│ (CLI)    │    messages     │   (daemon)   │                  │              │
└──────────┘                  └──────────────┘                  └──────────────┘
```

## NATS Subjects

clog-store subscribes to `claude.>` and stores events from these subjects:

### Task Events
- `claude.tasks.started` - Task has started
- `claude.tasks.completed` - Task finished successfully
- `claude.tasks.blocked` - Task is blocked/waiting
- `claude.tasks` - Default task subject

### Question Events
- `claude.questions.waiting` - Waiting for user answer
- `claude.questions.asked` - Question was asked

### Progress Events
- `claude.progress.update` - Progress update

### Session Events
- `claude.session.started` - Session started
- `claude.session.completed` - Session ended

## Message Format

Each message contains:

```json
{
  "event": "claude.tasks.started",
  "timestamp": "2025-10-20T12:34:56Z",
  "session_id": "10b9ec9a-2c42-4049-841c-2e406424021d",
  "message": "Adding structured logging middleware",
  "user_prompt": "Add logging to the API endpoints",
  "state": "in_progress",
  "task_num": "3/15"
}
```

## Database Schema

```sql
CREATE TABLE events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event TEXT NOT NULL,
    timestamp DATETIME NOT NULL,
    session_id TEXT,
    message TEXT NOT NULL,
    user_prompt TEXT,
    state TEXT,
    task_num TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

Indexes on: `session_id`, `timestamp`, `event`, `state`

## Querying the Database

### Using SQLite

```bash
sqlite3 data/clog.db

-- Get all events for a session
SELECT * FROM events
WHERE session_id = 'your-session-id'
ORDER BY timestamp;

-- Task completion rate by day
SELECT
  DATE(timestamp) as day,
  COUNT(CASE WHEN state = 'completed' THEN 1 END) as completed,
  COUNT(CASE WHEN state = 'in_progress' THEN 1 END) as started
FROM events
WHERE event LIKE 'claude.tasks%'
GROUP BY DATE(timestamp);
```

### Using DuckDB

```bash
duckdb

-- Load SQLite extension and query
INSTALL sqlite;
LOAD sqlite;

SELECT * FROM sqlite_scan('data/clog.db', 'events')
WHERE session_id IS NOT NULL
LIMIT 10;
```

## Development

### Available Tasks

```bash
task --list
```

Common tasks:
- `task build` - Build the application
- `task test` - Run tests
- `task test-coverage` - Run tests with coverage report
- `task sqlc` - Regenerate sqlc code (after SQL changes)
- `task lint` - Run linters
- `task docker-build` - Build Docker image
- `task clean` - Clean build artifacts

### Project Structure

```
clog-store/
├── cmd/
│   └── main.go              # Daemon entrypoint
├── internal/
│   ├── config/              # Configuration management
│   ├── db/                  # sqlc generated code
│   ├── store/               # High-level store logic
│   └── subscriber/          # NATS subscription logic
├── sql/
│   ├── schema.sql           # Database schema
│   └── queries.sql          # sqlc queries
├── sqlc.yaml                # sqlc configuration
├── Taskfile.yml             # Task automation
├── Dockerfile               # Multi-stage build
├── docker-compose.yml       # Example deployment
└── README.md
```

### Making Schema Changes

1. Update `sql/schema.sql` and/or `sql/queries.sql`
2. Regenerate sqlc code: `task sqlc`
3. Run tests: `task test`

## Deployment

### Production Deployment (ghcr.io + Litestream)

Pull and run the production image with Litestream backup to Backblaze B2:

```bash
# Pull the latest image
docker pull ghcr.io/danielmichaels/clog-store:latest

# Run with Litestream enabled (see docker-compose.prod.yml)
# First, set up your .env file with B2 credentials
cp .env.example .env
# Edit .env with your Backblaze B2 settings

# Run with production compose file
docker-compose -f docker-compose.prod.yml up -d

# Or use task runner
task docker-run-prod
```

**Environment variables required for production:**
- `LITESTREAM_ENABLED=true`
- `LITESTREAM_ACCESS_KEY_ID` - Your Backblaze B2 Key ID
- `LITESTREAM_SECRET_ACCESS_KEY` - Your Backblaze B2 Application Key
- `LITESTREAM_BUCKET` - Your B2 bucket name
- `LITESTREAM_ENDPOINT` - B2 S3-compatible endpoint (e.g., `https://s3.us-west-004.backblazeb2.com`)

### Setting Up Backblaze B2 for Litestream

1. **Create a Backblaze B2 account** at https://www.backblaze.com/b2/sign-up.html

2. **Create a bucket**:
   - Go to "Buckets" → "Create a Bucket"
   - Name it (e.g., `clog-store-backups`)
   - Set to "Private" access
   - Enable "Object Lock" for additional protection (optional)

3. **Create Application Keys**:
   - Go to "App Keys" → "Add a New Application Key"
   - Name: `clog-store-litestream`
   - Access: Allow access to bucket(s) → Select your bucket
   - Permissions: Read and Write
   - Copy the `keyID` and `applicationKey` (you'll only see this once!)

4. **Get your S3 endpoint**:
   - In your bucket details, find the "Endpoint" field
   - Format: `https://s3.<region>.backblazeb2.com`
   - Example: `https://s3.us-west-004.backblazeb2.com`

5. **Configure environment variables**:
   ```bash
   LITESTREAM_ENABLED=true
   LITESTREAM_ACCESS_KEY_ID=<your-keyID>
   LITESTREAM_SECRET_ACCESS_KEY=<your-applicationKey>
   LITESTREAM_BUCKET=clog-store-backups
   LITESTREAM_ENDPOINT=https://s3.us-west-004.backblazeb2.com
   ```

### Disaster Recovery

**Automatic Restore:**
When you start clog-store with Litestream enabled, it automatically restores from the latest backup if no local database exists.

**Manual Restore:**
```bash
# Restore database from Backblaze B2
docker run --rm \
  -e LITESTREAM_ACCESS_KEY_ID=<your-keyID> \
  -e LITESTREAM_SECRET_ACCESS_KEY=<your-applicationKey> \
  -e LITESTREAM_BUCKET=<your-bucket> \
  -e LITESTREAM_ENDPOINT=<your-endpoint> \
  -v $(pwd)/data:/data \
  ghcr.io/danielmichaels/clog-store:latest \
  litestream restore -config /app/litestream.yml /data/clog.db

# Verify the restored database
sqlite3 data/clog.db "SELECT COUNT(*) FROM events;"
```

**Point-in-Time Recovery:**
```bash
# Restore to a specific timestamp
docker run --rm \
  -e LITESTREAM_ACCESS_KEY_ID=<your-keyID> \
  -e LITESTREAM_SECRET_ACCESS_KEY=<your-applicationKey> \
  -e LITESTREAM_BUCKET=<your-bucket> \
  -e LITESTREAM_ENDPOINT=<your-endpoint> \
  -v $(pwd)/data:/data \
  ghcr.io/danielmichaels/clog-store:latest \
  litestream restore -config /app/litestream.yml -timestamp 2025-10-20T12:00:00Z /data/clog.db
```

### Publishing Custom Images

Build and push your own images to ghcr.io:

```bash
# Authenticate to GitHub Container Registry
echo $GITHUB_TOKEN | docker login ghcr.io -u USERNAME --password-stdin

# Build and push multi-arch image (requires Docker Buildx)
task docker-publish

# Or build and push local architecture only
task docker-publish-local
```

The GitHub Actions workflow automatically builds and publishes images on:
- Pushes to `main` branch → `latest` tag
- Git tags (e.g., `v1.2.3`) → version-specific tags

### Standalone Docker (Local Development)

```bash
# Build image locally
docker build -t clog-store:latest .

# Run (connect to external NATS, no Litestream)
docker run -d \
  --name clog-store \
  -e NATS_URL=nats://your-nats-server:4222 \
  -e NATS_USERNAME=admin \
  -e NATS_PASSWORD=password \
  -e DB_PATH=/data/clog.db \
  -e LITESTREAM_ENABLED=false \
  -v $(pwd)/data:/data \
  -p 7070:7070 \
  clog-store:latest
```

### Kubernetes

Example deployment:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: clog-store
spec:
  replicas: 1
  selector:
    matchLabels:
      app: clog-store
  template:
    metadata:
      labels:
        app: clog-store
    spec:
      containers:
      - name: clog-store
        image: clog-store:latest
        env:
        - name: NATS_URL
          value: "nats://nats:4222"
        - name: DB_PATH
          value: "/data/clog.db"
        volumeMounts:
        - name: data
          mountPath: /data
        livenessProbe:
          httpGet:
            path: /healthz
            port: 7070
          initialDelaySeconds: 10
          periodSeconds: 30
      volumes:
      - name: data
        persistentVolumeClaim:
          claimName: clog-store-data
```

## Health Checks

The `/healthz` endpoint returns:
- `200 OK` - NATS connected and database accessible
- `503 Service Unavailable` - NATS disconnected or database error

```bash
# Check health
curl http://localhost:7070/healthz
```

## Troubleshooting

### Connection Issues

Enable verbose logging to see detailed connection information:

```bash
VERBOSE=true ./clog-store
```

### Database Issues

Check database file permissions:

```bash
ls -la data/clog.db*
```

WAL files (`*.db-wal`, `*.db-shm`) should exist when the database is active.

### NATS Authentication

Verify NATS credentials are correct:

```bash
# Test with nats CLI
nats --server=nats://localhost:4222 \
     --user=admin \
     --password=password \
     pub claude.test "test message"
```

## License

MIT License - see LICENSE file for details

## Related Projects

- [clog](https://github.com/danielmichaels/clog) - The CLI that publishes events to NATS
- [NATS](https://nats.io/) - The messaging system
- [sqlc](https://sqlc.dev/) - Type-safe SQL code generation
