-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS orders(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    total_price NUMERIC(10, 2) NOT NULL,
    transaction_id UUID,
    status order_status NOT NULL DEFAULT 'pending_payment',
    payment_method payment_method NOT NULL DEFAULT 'unknown',
    UNIQUE (user_id, transaction_id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS orders;
-- +goose StatementEnd
