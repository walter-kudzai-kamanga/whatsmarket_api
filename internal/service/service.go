package service

import (
	"strings"

	"whatsmarket/internal/models"
	"whatsmarket/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service { return &Service{store: s} }

func (s *Service) Vendors() []models.Vendor  { return s.store.Vendors() }
func (s *Service) Products() []models.Product { return s.store.Products() }

func (s *Service) CreateBooking(phone, vendorID, serviceName string) models.Booking {
	return s.store.SaveBooking(models.Booking{
		UserPhone: phone,
		VendorID:  vendorID,
		Service:   serviceName,
	})
}

func (s *Service) Search(q string) (vendors []models.Vendor, products []models.Product) {
	q = strings.ToLower(q)
	for _, v := range s.Vendors() {
		if strings.Contains(strings.ToLower(v.Name), q) ||
			strings.Contains(strings.ToLower(string(v.Type)), q) ||
			strings.Contains(strings.ToLower(v.Suburb), q) {
			vendors = append(vendors, v)
		}
	}
	for _, p := range s.Products() {
		if strings.Contains(strings.ToLower(p.Name), q) ||
			strings.Contains(strings.ToLower(p.Category), q) ||
			strings.Contains(strings.ToLower(p.Suburb), q) {
			products = append(products, p)
		}
	}
	return
}
