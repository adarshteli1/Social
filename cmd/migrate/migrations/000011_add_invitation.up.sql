CREATE TABLE IF NOT EXISTS user_invitations(
    token bytea PRIMARY KEY,
    user_id bigint NOT NULL,
    expiry TIMESTAMP(0) with time zone NOT NULL
);