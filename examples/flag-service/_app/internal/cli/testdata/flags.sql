CREATE TABLE flags (
    key TEXT PRIMARY KEY,
    enabled INTEGER NOT NULL CHECK (enabled IN (0, 1)),
    expires_at INTEGER
);

INSERT INTO flags (key, enabled, expires_at) VALUES
    ('checkout', 1, 1893499200),
    ('always', 1, NULL),
    ('disabled', 0, NULL),
    ('expired', 1, 0);
