# WhatsApp + Marketplace API

## Core
- `GET /health`
- `GET /stats`

## Auth
- `POST /auth/register`
- `POST /auth/login`
- Use `Authorization: Bearer <token>` for protected write endpoints.

## Vendors / Service Booking
- `GET /vendors?type=plumber&suburb=Avondale&verified=true`
- `POST /vendors` (protected: vendor/admin token; auto-picks `lat`/`lng` from suburb if omitted)
- `GET /vendors/nearby?type=electrician&lat=-17.82&lng=31.05&max_km=15`
- `GET /availability?vendor_id=v1`
- `POST /bookings`
- `GET /bookings?phone=+263700000001`
- `PATCH /bookings/status`

## Marketplace
- `GET /products?category=Electronics&suburb=Belvedere&in_stock=true`
- `POST /products` (protected: vendor/admin token; multipart form-data with `images`/`images[]` and `videos`/`videos[]`)
- `GET /products/compare?name=phone charger`
- `GET /search?q=electrician&category=Electrical&suburb=Belvedere`

## Notifications
- `POST /notifications/reminders` (protected: vendor/admin token)

## Security
- Password policy: minimum 8 chars with uppercase, lowercase, number, special char.
- Upload controls: file count limits, max file size, and MIME/extension validation.
- Global IP rate limiting enabled.
- Postgres is the required persistence store.

## WhatsApp Webhook
- `GET /webhook`
- `POST /webhook`

Intent parser supports phrases like:
- `need electrician near me`
- `compare phone charger price`
- `book plumber`
