package memory

import (
	"errors"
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
	reminders []models.Reminder
	users []models.User
}

func New() *MemoryStore {
	s := &MemoryStore{}
	s.Seed()
	return s
}

func (s *MemoryStore) Seed() {
	s.vendors = []models.Vendor{
		{ID: "v1", Name: "Moyo Plumbing", Type: models.ServicePlumber, Phone: "+263700000001", City: "Harare", Suburb: "Avondale", Address: "12 Samora Machel", Lat: -17.793, Lng: 31.049, Verified: true, Rating: 4.7, Badge: "verified", AvailableSlots: []string{"2026-07-09T09:00:00Z", "2026-07-09T14:00:00Z", "2026-07-10T10:00:00Z"}},
		{ID: "v2", Name: "Bright Spark Electric", Type: models.ServiceElectrician, Phone: "+263700000002", City: "Harare", Suburb: "Belvedere", Address: "8 Churchill Ave", Lat: -17.806, Lng: 31.032, Verified: true, Rating: 4.5, Badge: "top-rated", AvailableSlots: []string{"2026-07-09T11:00:00Z", "2026-07-09T15:30:00Z", "2026-07-11T08:00:00Z"}},
		{ID: "v3", Name: "Glow Salon", Type: models.ServiceSalon, Phone: "+263700000003", City: "Harare", Suburb: "Borrowdale", Address: "22 Borrowdale Rd", Lat: -17.763, Lng: 31.093, Verified: false, Rating: 4.2, Badge: "new", AvailableSlots: []string{"2026-07-10T09:30:00Z", "2026-07-10T12:00:00Z"}},
	}
	s.products = []models.Product{
		{ID: "p1", VendorID: "v1", Name: "PVC Pipe 20mm", Category: "Hardware", Price: 3.50, Currency: "USD", City: "Harare", Suburb: "Avondale", Address: "12 Samora Machel", Lat: -17.793, Lng: 31.049, InStock: true, Direction: "https://maps.google.com/?q=-17.793,31.049"},
		{ID: "p2", VendorID: "v2", Name: "LED Bulb 9W", Category: "Electrical", Price: 2.00, Currency: "USD", City: "Harare", Suburb: "Belvedere", Address: "8 Churchill Ave", Lat: -17.806, Lng: 31.032, InStock: true, Direction: "https://maps.google.com/?q=-17.806,31.032"},
		{ID: "p3", VendorID: "v2", Name: "Phone Charger 20W", Category: "Electronics", Price: 7.20, Currency: "USD", City: "Harare", Suburb: "Belvedere", Address: "8 Churchill Ave", Lat: -17.806, Lng: 31.032, InStock: true, Direction: "https://maps.google.com/?q=-17.806,31.032"},
		{ID: "p4", VendorID: "v3", Name: "Phone Charger 20W", Category: "Electronics", Price: 6.80, Currency: "USD", City: "Harare", Suburb: "Borrowdale", Address: "22 Borrowdale Rd", Lat: -17.763, Lng: 31.093, InStock: false, Direction: "https://maps.google.com/?q=-17.763,31.093"},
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

func (s *MemoryStore) VendorByID(id string) (models.Vendor, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.vendors {
		if v.ID == id {
			return v, true
		}
	}
	return models.Vendor{}, false
}

func (s *MemoryStore) SaveVendor(v models.Vendor) models.Vendor {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v.ID == "" {
		v.ID = uuid.NewString()
	}
	s.vendors = append(s.vendors, v)
	return v
}

func (s *MemoryStore) SaveProduct(p models.Product) models.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	s.products = append(s.products, p)
	return p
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
		b.Status = models.BookingPending
	}
	if b.ScheduledAt == "" {
		b.ScheduledAt = time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	}
	s.bookings = append(s.bookings, b)
	return b
}

func (s *MemoryStore) UpdateBookingStatus(id string, status models.BookingStatus) (models.Booking, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.bookings {
		if b.ID == id {
			b.Status = status
			s.bookings[i] = b
			return b, true
		}
	}
	return models.Booking{}, false
}

func (s *MemoryStore) SaveReminder(reminder models.Reminder) models.Reminder {
	s.mu.Lock()
	defer s.mu.Unlock()
	reminder.ID = uuid.NewString()
	s.reminders = append(s.reminders, reminder)
	return reminder
}

func (s *MemoryStore) SaveUser(u models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.users {
		if existing.Phone == u.Phone {
			return models.User{}, errors.New("user already exists")
		}
	}
	u.ID = uuid.NewString()
	s.users = append(s.users, u)
	return u, nil
}

func (s *MemoryStore) UserByPhone(phone string) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Phone == phone {
			return u, true
		}
	}
	return models.User{}, false
}
