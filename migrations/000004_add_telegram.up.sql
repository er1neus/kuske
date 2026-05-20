ALTER TABLE users ADD COLUMN telegram_chat_id BIGINT;
ALTER TABLE users ADD COLUMN telegram_link_token VARCHAR(32);
ALTER TABLE users ADD COLUMN telegram_token_exp TIMESTAMPTZ;