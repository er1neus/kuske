CREATE TABLE user_settings (
    user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    max_load_per_day SMALLINT  NOT NULL DEFAULT 15,
    horizon_days     SMALLINT  NOT NULL DEFAULT 14,
    lock_current     BOOLEAN   NOT NULL DEFAULT TRUE,
    off_days         INTEGER[] NOT NULL DEFAULT '{0,6}'
);
