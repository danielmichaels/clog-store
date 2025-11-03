-- name: CreateEvent :one
INSERT INTO events (
    event,
    timestamp,
    session_id,
    message,
    user_prompt,
    response_text,
    tool_name,
    state,
    task_num
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetEventsBySession :many
SELECT * FROM events
WHERE session_id = ?
ORDER BY timestamp ASC;

-- name: GetEventsByDateRange :many
SELECT * FROM events
WHERE timestamp BETWEEN ? AND ?
ORDER BY timestamp ASC;

-- name: GetRecentEvents :many
SELECT * FROM events
ORDER BY timestamp DESC
LIMIT ?;

-- name: CountEventsByType :one
SELECT COUNT(*) FROM events
WHERE event LIKE ?;

-- name: GetAllSessions :many
SELECT DISTINCT session_id FROM events
WHERE session_id IS NOT NULL
ORDER BY session_id;
