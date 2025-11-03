#!/bin/sh
set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

log_info() {
    echo "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo "${RED}[ERROR]${NC} $1"
}

# Check if Litestream is enabled
if [ "${LITESTREAM_ENABLED:-false}" = "true" ]; then
    log_info "Litestream replication enabled"

    # Verify required environment variables
    if [ -z "$LITESTREAM_BUCKET" ] || [ -z "$LITESTREAM_ENDPOINT" ] || \
       [ -z "$LITESTREAM_ACCESS_KEY_ID" ] || [ -z "$LITESTREAM_SECRET_ACCESS_KEY" ]; then
        log_error "Missing required Litestream environment variables:"
        log_error "  LITESTREAM_BUCKET, LITESTREAM_ENDPOINT,"
        log_error "  LITESTREAM_ACCESS_KEY_ID, LITESTREAM_SECRET_ACCESS_KEY"
        exit 1
    fi

    # Ensure data directory exists
    mkdir -p /data

    # Restore database from backup if it doesn't exist locally
    if [ ! -f /data/clog.db ]; then
        log_info "Database not found locally. Attempting to restore from Backblaze B2..."
        if litestream restore -if-replica-exists -config /app/litestream.yml /data/clog.db; then
            log_info "Database restored successfully from backup"
        else
            log_warn "No existing backup found or restore failed. Starting with fresh database."
        fi
    else
        log_info "Database exists locally at /data/clog.db"
    fi

    # Start Litestream replication in the background
    log_info "Starting Litestream replication..."
    litestream replicate -config /app/litestream.yml &
    LITESTREAM_PID=$!
    log_info "Litestream started with PID $LITESTREAM_PID"

    # Trap SIGTERM and SIGINT for graceful shutdown
    shutdown() {
        log_info "Received shutdown signal. Stopping services gracefully..."

        # Stop clog-store first (if it's running)
        if [ -n "$CLOG_PID" ]; then
            log_info "Stopping clog-store (PID $CLOG_PID)..."
            kill -TERM "$CLOG_PID" 2>/dev/null || true
            wait "$CLOG_PID" 2>/dev/null || true
        fi

        # Stop Litestream and wait for final sync
        if [ -n "$LITESTREAM_PID" ]; then
            log_info "Stopping Litestream and waiting for final sync..."
            kill -TERM "$LITESTREAM_PID" 2>/dev/null || true
            wait "$LITESTREAM_PID" 2>/dev/null || true
            log_info "Litestream stopped. Final sync completed."
        fi

        exit 0
    }

    trap shutdown SIGTERM SIGINT

    # Start clog-store
    log_info "Starting clog-store..."
    /app/clog-store serve "$@" &
    CLOG_PID=$!
    log_info "clog-store started with PID $CLOG_PID"

    # Wait for clog-store to exit
    wait "$CLOG_PID"
    CLOG_EXIT_CODE=$?

    # If clog-store exits, stop Litestream
    log_warn "clog-store exited with code $CLOG_EXIT_CODE"
    if [ -n "$LITESTREAM_PID" ]; then
        log_info "Stopping Litestream..."
        kill -TERM "$LITESTREAM_PID" 2>/dev/null || true
        wait "$LITESTREAM_PID" 2>/dev/null || true
    fi

    exit $CLOG_EXIT_CODE
else
    # Litestream disabled - run clog-store directly
    log_info "Litestream replication disabled (local development mode)"
    log_info "Starting clog-store..."
    exec /app/clog-store serve "$@"
fi
