package models

type ServiceType string

const (
	ServicePlumber     ServiceType = "plumber"
	ServiceElectrician ServiceType = "electrician"
	ServiceSalon       ServiceType = "salon"
	ServiceClinic      ServiceType = "clinic"
)

type Vendor struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Type     ServiceType `json:"type"`
	Phone    string      `json:"phone"`
	City     string      `json:"city"`
	Suburb   string      `json:"suburb"`
	Address  string      `json:"address"`
	Lat      float64     `json:"lat"`
	Lng      float64     `json:"lng"`
	Verified bool        `json:"verified"`
}

type Product struct {
	ID       string  `json:"id"`
	VendorID string  `json:"vendor_id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
	City     string  `json:"city"`
	Suburb   string  `json:"suburb"`
	Address  string  `json:"address"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
	InStock  bool    `json:"in_stock"`
}

type Booking struct {
	ID          string `json:"id"`
	UserPhone   string `json:"user_phone"`
	VendorID    string `json:"vendor_id"`
	Service     string `json:"service"`
	Status      string `json:"status"`
	ScheduledAt string `json:"scheduled_at"`
}
