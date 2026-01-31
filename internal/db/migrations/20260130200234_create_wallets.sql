-- +goose Up
-- +goose StatementBegin
CREATE TABLE wallets (
  uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  amount DECIMAL(19,2),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE wallets;
-- +goose StatementEnd
