ALTER TABLE sessions
    ADD COLUMN sport TEXT NOT NULL DEFAULT 'running'
    CHECK (sport IN ('running', 'cycling'));

ALTER TABLE goals
    ADD COLUMN sport TEXT NOT NULL DEFAULT 'running'
    CHECK (sport IN ('running', 'cycling'));

ALTER TABLE pbs
    ADD COLUMN sport TEXT NOT NULL DEFAULT 'running'
    CHECK (sport IN ('running', 'cycling'));
