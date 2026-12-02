-- +goose Up
CREATE TABLE environmentals(
id UUID PRIMARY KEY,
time TIMESTAMP NOT NULL,
temperature DECIMAL NOT NULL,
humidity DECIMAL NOT NULL
);

-- +goose Down
DROP TABLE enivronmentals;
