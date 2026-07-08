# WhatsMarket Starter

Go backend starter for a WhatsApp booking API + local SME marketplace.

## Run
1. Copy .env.example to .env
2. Set your Meta WhatsApp credentials
3. go run ./cmd/api
4. killing processes on a port sudo lsof -i :8080
5. terminate sudo kill -9 PID

## What this API supports
- Service booking module (plumbers, electricians, salons, clinics)
- JWT auth module (`/auth/register`, `/auth/login`)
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