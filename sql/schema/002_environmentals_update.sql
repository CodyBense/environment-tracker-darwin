-- +goose Up
ALTER TABLE enivronmentals ALTER COLUMN temperature TYPE real
ALTER TABLE enivronmentals ALTER COLUMN humidity TYPE real
