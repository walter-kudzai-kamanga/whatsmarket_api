# WhatsMarket Starter

Go backend starter for a WhatsApp booking API + local SME marketplace.

## Run
1. Copy .env.example to .env
2. Set your Meta WhatsApp credentials
3. go run ./cmd/api
4. killing processes on a port sudo lsof -i :8080
5. terminate sudo kill -9 PID
6. you need to export the db:export DATABASE_URL="postgres://user:password@localhost:5432/whatsmarket?sslmode=disable"

go run ./cmd/api

## What this API supports
- Service booking module (plumbers, electricians, salons, clinics)
- JWT auth module (`/auth/register`, `/auth/login`)
- Role-protected write endpoints using Bearer JWT
- Vendor profiles with verification badges and ratings
- Vendor registration with automatic location fallback from suburb
- Proper distance search using Haversine (`/vendors/nearby`)
- Vendor availability slots for booking
- Booking lifecycle statuses: `pending`, `accepted`, `in_progress`, `completed`, `cancelled`
- Reminder creation endpoint for WhatsApp/app notifications
- Marketplace products with seller location + directions
- Marketplace product registration with picture and video uploads
- Product price comparison across sellers
- Search and filtering by category, suburb, and verification status
- WhatsApp intent parser for `book`, `compare`, and `near me` requests
- Postgres persistence option with SQL migrations in `migrations/`
- Postgres-only runtime persistence with connection pooling and health ping
- Security hardening: password policy, upload validation, security headers, rate limiting

## Main endpoints
- `POST /auth/register`
- `POST /auth/login`
- `GET /vendors`
- `POST /vendors`
- `GET /vendors/nearby`
- `GET /availability`
- `POST /bookings`
- `GET /bookings`
- `PATCH /bookings/status`
- `GET /products`
- `POST /products`
- `GET /products/compare`
- `GET /search`
- `POST /notifications/reminders`
- `GET /webhook`
- `POST /webhook`

## Important for you
Set these in `.env`:

- `STORE_DRIVER=postgres`
- `DATABASE_URL=postgres://...`
- `JWT_SECRET=<strong-random-secret>`