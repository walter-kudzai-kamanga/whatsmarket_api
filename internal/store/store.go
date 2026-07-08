package store

import "whatsmarket/internal/models"

type Store interface {
	Seed()
	Vendors() []models.Vendor
	Products() []models.Product
	VendorByID(string) (models.Vendor, bool)
	SaveVendor(models.Vendor) models.Vendor
	SaveProduct(models.Product) models.Product
	SaveBooking(models.Booking) models.Booking
	Bookings() []models.Booking
	UpdateBookingStatus(string, models.BookingStatus) (models.Booking, bool)
	SaveReminder(models.Reminder) models.Reminder
	SaveUser(models.User) (models.User, error)
	UserByPhone(string) (models.User, bool)
}
