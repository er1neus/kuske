ALTER TABLE users 
    ADD CONSTRAINT uk_telegram_chat_id UNIQUE (telegram_chat_id);