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
	case req.URL.Path == "/vendors" && req.Method == http.MethodGet:
		r.hh.Vendors(w, req)
	case req.URL.Path == "/products" && req.Method == http.MethodGet:
		r.hh.Products(w, req)
	case req.URL.Path == "/search" && req.Method == http.MethodGet:
		r.hh.Search(w, req)
	case req.URL.Path == "/bookings" && req.Method == http.MethodPost:
		r.hh.CreateBooking(w, req)
	case req.URL.Path == "/webhook" && req.Method == http.MethodGet:
		r.wh.Verify(w, req)
	case req.URL.Path == "/webhook" && req.Method == http.MethodPost:
		r.wh.Webhook(w, req)
	default:
		http.NotFound(w, req)
	}
}
