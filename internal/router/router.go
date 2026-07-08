package router

import (
	"net/http"

	httphandlers "whatsmarket/internal/handlers/http"
	"whatsmarket/internal/handlers/whatsapp"
)

type Router struct {
	hh *httphandlers.Handler
	wh *whatsapp.Handler
}

func New(hh *httphandlers.Handler, wh *whatsapp.Handler) *Router {
	return &Router{hh: hh, wh: wh}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Set common headers
	w.Header().Set("X-Content-Type-Options", "nosniff")

	switch {
	case req.URL.Path == "/health" && req.Method == http.MethodGet:
		r.hh.Health(w, req)
	case req.URL.Path == "/auth/register" && req.Method == http.MethodPost:
		r.hh.Register(w, req)
	case req.URL.Path == "/auth/login" && req.Method == http.MethodPost:
		r.hh.Login(w, req)
	case req.URL.Path == "/vendors" && req.Method == http.MethodGet:
		r.hh.Vendors(w, req)
	case req.URL.Path == "/vendors" && req.Method == http.MethodPost:
		r.hh.RegisterVendor(w, req)
	case req.URL.Path == "/vendors/nearby" && req.Method == http.MethodGet:
		r.hh.VendorsNearby(w, req)
	case req.URL.Path == "/availability" && req.Method == http.MethodGet:
		r.hh.Availability(w, req)
	case req.URL.Path == "/products" && req.Method == http.MethodGet:
		r.hh.Products(w, req)
	case req.URL.Path == "/products" && req.Method == http.MethodPost:
		r.hh.RegisterProduct(w, req)
	case req.URL.Path == "/products/compare" && req.Method == http.MethodGet:
		r.hh.CompareProducts(w, req)
	case req.URL.Path == "/search" && req.Method == http.MethodGet:
		r.hh.Search(w, req)
	case req.URL.Path == "/bookings" && req.Method == http.MethodPost:
		r.hh.CreateBooking(w, req)
	case req.URL.Path == "/bookings" && req.Method == http.MethodGet:
		r.hh.Bookings(w, req)
	case req.URL.Path == "/bookings/status" && req.Method == http.MethodPatch:
		r.hh.UpdateBookingStatus(w, req)
	case req.URL.Path == "/notifications/reminders" && req.Method == http.MethodPost:
		r.hh.CreateReminder(w, req)
	case req.URL.Path == "/stats" && req.Method == http.MethodGet:
		r.hh.Stats(w, req)
	case req.URL.Path == "/webhook" && req.Method == http.MethodGet:
		r.wh.Verify(w, req)
	case req.URL.Path == "/webhook" && req.Method == http.MethodPost:
		r.wh.Webhook(w, req)
	default:
		http.NotFound(w, req)
	}
}
