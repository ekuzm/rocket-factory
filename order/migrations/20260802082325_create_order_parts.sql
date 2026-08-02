-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS order_parts(
	id UUID PRIMARY KEY,
	order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_parts;
-- +goose StatementEnd
