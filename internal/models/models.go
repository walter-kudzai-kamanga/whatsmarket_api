package models

type ServiceType string

const (
	ServicePlumber     ServiceType = "plumber"
	ServiceElectrician ServiceType = "electrician"
	ServiceSalon       ServiceType = "salon"
	ServiceClinic      ServiceType = "clinic"
)

type BookingStatus string

const (
	BookingPending    BookingStatus = "pending"
	BookingAccepted   BookingStatus = "accepted"
	BookingInProgress BookingStatus = "in_progress"
	BookingCompleted  BookingStatus = "completed"
	BookingCancelled  BookingStatus = "cancelled"
)

type Vendor struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Type          ServiceType `json:"type"`
	Phone         string      `json:"phone"`
	City          string      `json:"city"`
	Suburb        string      `json:"suburb"`
	Address       string      `json:"address"`
	Lat           float64     `json:"lat"`
	Lng           float64     `json:"lng"`
	Verified      bool        `json:"verified"`
	Rating        float64     `json:"rating"`
	Badge         string      `json:"badge"`
	AvailableSlots []string   `json:"available_slots"`
}

type Product struct {
	ID        string  `json:"id"`
	VendorID  string  `json:"vendor_id"`
	Name      string  `json:"name"`
	Category  string  `json:"category"`
	Price     float64 `json:"price"`
	Currency  string  `json:"currency"`
	City      string  `json:"city"`
	Suburb    string  `json:"suburb"`
	Address   string  `json:"address"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	InStock   bool    `json:"in_stock"`
	Direction string  `json:"direction"`
	Images    []string `json:"images,omitempty"`
	Videos    []string `json:"videos,omitempty"`
}

type Booking struct {
	ID          string        `json:"id"`
	UserPhone   string        `json:"user_phone"`
	VendorID    string        `json:"vendor_id"`
	Service     string        `json:"service"`
	Status      BookingStatus `json:"status"`
	ScheduledAt string        `json:"scheduled_at"`
	Notes       string        `json:"notes,omitempty"`
}

type Reminder struct {
	ID        string `json:"id"`
	BookingID string `json:"booking_id"`
	Channel   string `json:"channel"`
	Message   string `json:"message"`
	SendAt    string `json:"send_at"`
}

type UserRole string

const (
	RoleCustomer UserRole = "customer"
	RoleVendor   UserRole = "vendor"
	RoleAdmin    UserRole = "admin"
)

type User struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Phone        string   `json:"phone"`
	Email        string   `json:"email"`
	PasswordHash string   `json:"-"`
	Role         UserRole `json:"role"`
}
