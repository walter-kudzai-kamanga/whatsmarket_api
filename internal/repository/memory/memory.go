package memory

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"whatsmarket/internal/models"
)

type MemoryStore struct {
	mu       sync.RWMutex
	vendors  []models.Vendor
	products []models.Product
	bookings []models.Booking
}

func New() *MemoryStore {
	s := &MemoryStore{}
	s.Seed()
	return s
}

func (s *MemoryStore) Seed() {
	s.vendors = []models.Vendor{
		{ID: "v1", Name: "Moyo Plumbing", Type: models.ServicePlumber, Phone: "+263700000001", City: "Harare", Suburb: "Avondale", Address: "12 Samora Machel", Lat: -17.793, Lng: 31.049, Verified: true},
		{ID: "v2", Name: "Bright Spark Electric", Type: models.ServiceElectrician, Phone: "+263700000002", City: "Harare", Suburb: "Belvedere", Address: "8 Churchill Ave", Lat: -17.806, Lng: 31.032, Verified: true},
	}
	s.products = []models.Product{
		{ID: "p1", VendorID: "v1", Name: "PVC Pipe 20mm", Category: "Hardware", Price: 3.50, Currency: "USD", City: "Harare", Suburb: "Avondale", Address: "12 Samora Machel", Lat: -17.793, Lng: 31.049, InStock: true},
		{ID: "p2", VendorID: "v2", Name: "LED Bulb 9W", Category: "Electrical", Price: 2.00, Currency: "USD", City: "Harare", Suburb: "Belvedere", Address: "8 Churchill Ave", Lat: -17.806, Lng: 31.032, InStock: true},
	}
}

func (s *MemoryStore) Vendors() []models.Vendor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Vendor(nil), s.vendors...)
}

func (s *MemoryStore) Products() []models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Product(nil), s.products...)
}

func (s *MemoryStore) Bookings() []models.Booking {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Booking(nil), s.bookings...)
}

func (s *MemoryStore) SaveBooking(b models.Booking) models.Booking {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = uuid.NewString()
	if b.Status == "" {
		b.Status = "pending"
	}
	if b.ScheduledAt == "" {
		b.ScheduledAt = time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	}
	s.bookings = append(s.bookings, b)
	return b
}
