-- +goose Up
CREATE TABLE environmentals(
id UUID PRIMARY KEY,
created_at TIMESTAMP NOT NULL,
temperature REAL NOT NULL,
humidity REAL NOT NULL
);

-- +goose Down
DROP TABLE environmentals;
