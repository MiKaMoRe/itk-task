-- +goose Up
-- +goose StatementBegin
INSERT INTO wallets (uuid, amount, updated_at, created_at) VALUES
  ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 1000.00, NOW(), NOW()),
  ('b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 2500.50, NOW(), NOW()),
  ('c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 500.75, NOW(), NOW()),
  ('d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a44', 10000.00, NOW(), NOW()),
  ('e4eebc99-9c0b-4ef8-bb6d-6bb9bd380a55', 0.00, NOW(), NOW()),
  ('f5eebc99-9c0b-4ef8-bb6d-6bb9bd380a66', 7500.25, NOW(), NOW()),
  ('06eebc99-9c0b-4ef8-bb6d-6bb9bd380a77', 150.99, NOW(), NOW()),
  ('17eebc99-9c0b-4ef8-bb6d-6bb9bd380a88', 3200.00, NOW(), NOW()),
  ('28eebc99-9c0b-4ef8-bb6d-6bb9bd380a99', 890.45, NOW(), NOW()),
  ('39eebc99-9c0b-4ef8-bb6d-6bb9bd380aaa', 5000.00, NOW(), NOW());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM wallets WHERE uuid IN (
  'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
  'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22',
  'c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33',
  'd3eebc99-9c0b-4ef8-bb6d-6bb9bd380a44',
  'e4eebc99-9c0b-4ef8-bb6d-6bb9bd380a55',
  'f5eebc99-9c0b-4ef8-bb6d-6bb9bd380a66',
  '06eebc99-9c0b-4ef8-bb6d-6bb9bd380a77',
  '17eebc99-9c0b-4ef8-bb6d-6bb9bd380a88',
  '28eebc99-9c0b-4ef8-bb6d-6bb9bd380a99',
  '39eebc99-9c0b-4ef8-bb6d-6bb9bd380aaa'
);
-- +goose StatementEnd
