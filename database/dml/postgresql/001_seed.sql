INSERT INTO users(username) VALUES ('demo') ON CONFLICT(username) DO NOTHING;
