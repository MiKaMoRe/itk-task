# Wallet API
REST API service for managing digital wallets - deposits, withdrawals, and transfers between wallets.
Stack: Go, Gin, PostgreSQL (via GORM + pgx), Docker + docker-compose, nginx, certify for tests

### Endpoints
`GET /api/v1/wallets/:uuid` - get wallet balance
`POST /api/v1/wallet` - deposit/withdraw
`POST /api/v1/wallet/transfer` - transfer between wallets

### Setup
- Create `config.env`. Use `config.env.example` as reference
- Run `docker compose up -d --build`
- Run migrations by: `go run cmd/scripts/main.go migration up`
- Seed database using: `go run cmd/scripts/main.go seeds up`

Now database have these wallets:
```
  'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'
  'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22'
  'c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33'
  'd3eebc99-9c0b-4ef8-bb6d-6bb9bd380a44'
  'e4eebc99-9c0b-4ef8-bb6d-6bb9bd380a55'
  'f5eebc99-9c0b-4ef8-bb6d-6bb9bd380a66'
  '06eebc99-9c0b-4ef8-bb6d-6bb9bd380a77'
  '17eebc99-9c0b-4ef8-bb6d-6bb9bd380a88'
  '28eebc99-9c0b-4ef8-bb6d-6bb9bd380a99'
  '39eebc99-9c0b-4ef8-bb6d-6bb9bd380aaa'
```

### CLI
```
Usage: go run cmd/scripts/main.go <command> <action> [options]

Commands:
  migration    Manage database migrations
  seeds        Manage database seeds
	test         Run tests

Actions:
	test:
		run              Run tests
	seeds:
		create <name>    Create a new seed file
  	up               Apply seeds
  	down             Rollback seeds

	migrations:
  	create <name>    Create a new migration file
  	up               Apply migrations
  	down             Rollback migrations

Options:
  -dir <path>      Custom directory path

Examples:
	go run cmd/scripts/main.go migration create add_users_table
	go run cmd/scripts/main.go migration up
	go run cmd/scripts/main.go seeds create initial_data
	go run cmd/scripts/main.go seeds up -dir custom/seeds
```
