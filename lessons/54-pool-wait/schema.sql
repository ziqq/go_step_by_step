CREATE TABLE IF NOT EXISTS lesson54_messages (
    tenant_id bigint NOT NULL CHECK (tenant_id > 0),
    conversation_id bigint NOT NULL CHECK (conversation_id > 0),
    id bigint NOT NULL CHECK (id > 0),
    body text NOT NULL,
    PRIMARY KEY (tenant_id, conversation_id, id)
);
