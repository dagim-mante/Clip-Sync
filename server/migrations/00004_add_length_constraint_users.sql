-- +goose Up
ALTER TABLE users ADD CONSTRAINT users_name_length CHECK(char_length(name) BETWEEN 1 AND 100);

-- +goose Down
ALTER TABLE users DROP CONSTRAINT users_name_length;
