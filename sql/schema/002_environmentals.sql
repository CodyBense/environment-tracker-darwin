-- +goose Up
CREATE TABLE environmentals(
id UUID PRIMARY KEY,
created_at TIMESTAMP NOT NULL,
temperature DECIMAL NOT NULL,
humidity DECIMAL NOT NULL
);

-- +goose Down
DROP TABLE enivronmentals;
