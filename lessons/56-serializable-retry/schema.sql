CREATE TABLE IF NOT EXISTS lesson56_conversations (
    id bigint PRIMARY KEY,
    revision bigint NOT NULL CHECK (revision >= 0)
);

INSERT INTO lesson56_conversations (id, revision) VALUES (1, 0)
ON CONFLICT (id) DO NOTHING;
