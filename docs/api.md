# WhatsApp + Marketplace API

## Core
- `GET /health`
- `GET /stats`

## Auth
- `POST /auth/register`
- `POST /auth/login`

## Vendors / Service Booking
- `GET /vendors?type=plumber&suburb=Avondale&verified=true`
- `POST /vendors` (auto-picks `lat`/`lng` from suburb if omitted)
- `GET /vendors/nearby?type=electrician&lat=-17.82&lng=31.05&max_km=15`
- `GET /availability?vendor_id=v1`
- `POST /bookings`
- `GET /bookings?phone=+263700000001`
- `PATCH /bookings/status`

## Marketplace
- `GET /products?category=Electronics&suburb=Belvedere&in_stock=true`
- `POST /products` (multipart form-data with `images`/`images[]` and `videos`/`videos[]`)
- `GET /products/compare?name=phone charger`
- `GET /search?q=electrician&category=Electrical&suburb=Belvedere`

## Notifications
- `POST /notifications/reminders`

## WhatsApp Webhook
- `GET /webhook`
- `POST /webhook`

Intent parser supports phrases like:
- `need electrician near me`
- `compare phone charger price`
- `book plumber`
