package store

import "whatsmarket/internal/models"

type Store interface {
	Seed()
	Vendors() []models.Vendor
	Products() []models.Product
	SaveBooking(models.Booking) models.Booking
	Bookings() []models.Booking
}
