CREATE TABLE events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event TEXT NOT NULL,
    timestamp DATETIME NOT NULL,
    session_id TEXT,
    message TEXT NOT NULL,
    user_prompt TEXT,
    response_text TEXT,
    tool_name TEXT,
    state TEXT,
    task_num TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_session_id ON events(session_id);
CREATE INDEX idx_timestamp ON events(timestamp);
CREATE INDEX idx_event ON events(event);
CREATE INDEX idx_state ON events(state);
CREATE INDEX idx_tool_name ON events(tool_name);
