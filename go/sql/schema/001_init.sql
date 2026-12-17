-- +goose Up
CREATE TABLE users (
	id UUID PRIMARY KEY,
	created_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	updated_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	email TEXT NOT NULL UNIQUE,
	pass TEXT NOT NULL DEFAULT '',
	is_chirpy_red BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE chirps (
	id UUID PRIMARY KEY,
	created_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	updated_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	body TEXT NOT NULL,
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE refresh_tokens (
	token VARCHAR(64) PRIMARY KEY,
	created_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	updated_at TIMESTAMP NOT NULL DEFAULT (datetime('now', 'subsec')),
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TIMESTAMP NOT NULL,
	revoked_at TIMESTAMP
);

-- +goose StatementBegin
CREATE TRIGGER users_set_mtime AFTER UPDATE ON users
FOR EACH ROW
WHEN NEW.updated_at IS NULL OR NEW.updated_at IS OLD.updated_at
BEGIN
	UPDATE users SET updated_at = datetime('now', 'subsec') WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER chirps_set_mtime AFTER UPDATE ON chirps
FOR EACH ROW
WHEN NEW.updated_at IS NULL OR NEW.updated_at IS OLD.updated_at
BEGIN
	UPDATE chirps SET updated_at = datetime('now', 'subsec') WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER refresh_tokens_set_mtime AFTER UPDATE ON refresh_tokens
FOR EACH ROW
WHEN NEW.updated_at IS NULL OR NEW.updated_at IS OLD.updated_at
BEGIN
	UPDATE refresh_tokens SET updated_at = datetime('now', 'subsec') WHERE token = NEW.token;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER refresh_tokens_set_mtime;
DROP TRIGGER chirps_set_mtime;
DROP TRIGGER users_set_mtime;
DROP TABLE refresh_tokens;
DROP TABLE chirps;
DROP TABLE users;
