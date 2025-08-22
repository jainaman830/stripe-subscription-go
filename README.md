# Stripe Subscription Service (Go + Postgres + Stripe)

A simple subscription management service implementing:
- Users CRUD
- JWT authentication
- Stripe Customers & Subscriptions (promo codes supported)
- Tax calculation API (static rates by country)
- Stripe webhooks: `customer.subscription.updated`, `customer.subscription.deleted`
- Context timeouts, retry logic, graceful shutdown
- Unit tests

## Quick Start

```bash
cp .env.example .env
docker-compose up -d db
go mod tidy
go run ./cmd/server
```

Or run both services:
```bash
docker-compose up -d
```

### Stripe webhook (local)
```bash
stripe listen --forward-to localhost:8080/api/webhooks/stripe
```
Take the `whsec_...` from the CLI output and put it into `.env` as `STRIPE_WEBHOOK_SECRET`.

## Endpoints

### Auth & Users
- POST `/api/users` – create user
- POST `/api/login` – login, returns JWT
- GET `/api/users/:id`
- PATCH `/api/users/:id`
- DELETE `/api/users/:id`

### Stripe
- POST `/api/customers` – create a Stripe customer for a user (auth required)
- POST `/api/subscriptions` – create subscription for a customer (auth required)
- GET `/api/tax?customer_id=&country=IN&amount=1000` – returns tax amount

### Webhooks
- POST `/api/webhooks/stripe` – handles Stripe subscription update/delete

## Environment
See `.env.example`.

## Tests
```bash
go test ./... -v
```

_Last generated: 2025-08-22T16:28:32.415376Z_
