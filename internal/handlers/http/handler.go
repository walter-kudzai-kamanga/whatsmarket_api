package http

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"whatsmarket/internal/models"
	"whatsmarket/internal/service"
)

type Handler struct {
	svc *service.Service
}

func New(s *service.Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"ok": true}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name     string          `json:"name"`
		Phone    string          `json:"phone"`
		Email    string          `json:"email"`
		Password string          `json:"password"`
		Role     models.UserRole `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	user, token, err := h.svc.RegisterUser(req.Name, req.Phone, req.Email, req.Password, req.Role)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"user": user, "token": token})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	user, token, err := h.svc.Login(req.Phone, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": user, "token": token})
}

func (h *Handler) Vendors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	serviceType := r.URL.Query().Get("type")
	suburb := r.URL.Query().Get("suburb")
	verifiedOnly := strings.EqualFold(r.URL.Query().Get("verified"), "true")

	vendors := h.svc.FilterVendors(serviceType, suburb, verifiedOnly)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(vendors); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) RegisterVendor(w http.ResponseWriter, r *http.Request) {
	if _, err := h.requireAuth(r, models.RoleVendor, models.RoleAdmin); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req models.Vendor
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Phone == "" || req.Type == "" {
		http.Error(w, "name, phone and type are required", http.StatusBadRequest)
		return
	}
	if req.Lat == 0 || req.Lng == 0 {
		if latRaw, lngRaw := r.Header.Get("X-User-Lat"), r.Header.Get("X-User-Lng"); latRaw != "" && lngRaw != "" {
			if lat, err := strconv.ParseFloat(latRaw, 64); err == nil {
				req.Lat = lat
			}
			if lng, err := strconv.ParseFloat(lngRaw, 64); err == nil {
				req.Lng = lng
			}
		}
	}
	vendor := h.svc.RegisterVendor(req)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(vendor)
}

func (h *Handler) VendorsNearby(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	lat, err := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	if err != nil {
		http.Error(w, "lat is required and must be numeric", http.StatusBadRequest)
		return
	}
	lng, err := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if err != nil {
		http.Error(w, "lng is required and must be numeric", http.StatusBadRequest)
		return
	}
	maxKM := 10.0
	if raw := r.URL.Query().Get("max_km"); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil {
			maxKM = parsed
		}
	}
	serviceType := r.URL.Query().Get("type")
	results := h.svc.VendorsNear(serviceType, lat, lng, maxKM)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
}

func (h *Handler) Products(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	category := r.URL.Query().Get("category")
	suburb := r.URL.Query().Get("suburb")
	inStockOnly := strings.EqualFold(r.URL.Query().Get("in_stock"), "true")

	products := h.svc.FilterProducts(category, suburb, inStockOnly)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(products); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) RegisterProduct(w http.ResponseWriter, r *http.Request) {
	if _, err := h.requireAuth(r, models.RoleVendor, models.RoleAdmin); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		http.Error(w, "failed to parse multipart form", http.StatusBadRequest)
		return
	}

	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil {
		http.Error(w, "price is required and must be numeric", http.StatusBadRequest)
		return
	}
	lat := 0.0
	if raw := r.FormValue("lat"); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil {
			lat = parsed
		}
	}
	lng := 0.0
	if raw := r.FormValue("lng"); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil {
			lng = parsed
		}
	}
	inStock := true
	if raw := r.FormValue("in_stock"); raw != "" {
		if parsed, parseErr := strconv.ParseBool(raw); parseErr == nil {
			inStock = parsed
		}
	}

	images, err := saveUploadedFiles(r, "images", "uploads/products/images", "image")
	if err != nil {
		http.Error(w, "failed to save image files", http.StatusInternalServerError)
		return
	}
	imagesAlt, err := saveUploadedFiles(r, "images[]", "uploads/products/images", "image")
	if err != nil {
		http.Error(w, "failed to save image files", http.StatusInternalServerError)
		return
	}
	images = append(images, imagesAlt...)

	videos, err := saveUploadedFiles(r, "videos", "uploads/products/videos", "video")
	if err != nil {
		http.Error(w, "failed to save video files", http.StatusInternalServerError)
		return
	}
	videosAlt, err := saveUploadedFiles(r, "videos[]", "uploads/products/videos", "video")
	if err != nil {
		http.Error(w, "failed to save video files", http.StatusInternalServerError)
		return
	}
	videos = append(videos, videosAlt...)

	product := models.Product{
		VendorID:  r.FormValue("vendor_id"),
		Name:      r.FormValue("name"),
		Category:  r.FormValue("category"),
		Price:     price,
		Currency:  defaultString(r.FormValue("currency"), "USD"),
		City:      r.FormValue("city"),
		Suburb:    r.FormValue("suburb"),
		Address:   r.FormValue("address"),
		Lat:       lat,
		Lng:       lng,
		InStock:   inStock,
		Direction: r.FormValue("direction"),
		Images:    images,
		Videos:    videos,
	}
	if product.VendorID == "" || product.Name == "" || product.Category == "" {
		http.Error(w, "vendor_id, name and category are required", http.StatusBadRequest)
		return
	}

	created, err := h.svc.RegisterProduct(product)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query().Get("q")
	category := r.URL.Query().Get("category")
	suburb := r.URL.Query().Get("suburb")

	vendors, products := h.svc.Search(q)
	if latRaw, lngRaw := r.URL.Query().Get("lat"), r.URL.Query().Get("lng"); latRaw != "" && lngRaw != "" {
		lat, latErr := strconv.ParseFloat(latRaw, 64)
		lng, lngErr := strconv.ParseFloat(lngRaw, 64)
		if latErr == nil && lngErr == nil {
			maxKM := 20.0
			if raw := r.URL.Query().Get("max_km"); raw != "" {
				if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil {
					maxKM = parsed
				}
			}
			vendors, products = h.svc.SearchNearby(q, lat, lng, maxKM)
		}
	}
	if category != "" || suburb != "" {
		filteredVendors := make([]models.Vendor, 0, len(vendors))
		for _, v := range vendors {
			if suburb != "" && !strings.EqualFold(v.Suburb, suburb) {
				continue
			}
			filteredVendors = append(filteredVendors, v)
		}

		filteredProducts := make([]models.Product, 0, len(products))
		for _, p := range products {
			if category != "" && !strings.EqualFold(p.Category, category) {
				continue
			}
			if suburb != "" && !strings.EqualFold(p.Suburb, suburb) {
				continue
			}
			filteredProducts = append(filteredProducts, p)
		}
		vendors = filteredVendors
		products = filteredProducts
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"vendors":  vendors,
		"products": products,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Availability(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	vendorID := r.URL.Query().Get("vendor_id")
	if vendorID == "" {
		http.Error(w, "vendor_id is required", http.StatusBadRequest)
		return
	}

	slots, err := h.svc.AvailableSlots(vendorID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"vendor_id": vendorID,
		"slots":     slots,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) CompareProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	matches := h.svc.CompareProducts(name)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"query":      name,
		"results":    matches,
		"sort_order": "price_asc",
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Phone       string `json:"phone"`
		VendorID    string `json:"vendor_id"`
		Service     string `json:"service"`
		ScheduledAt string `json:"scheduled_at"`
		Notes       string `json:"notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Phone == "" || req.VendorID == "" || req.Service == "" {
		http.Error(w, "phone, vendor_id, and service are required", http.StatusBadRequest)
		return
	}

	booking, err := h.svc.CreateBooking(req.Phone, req.VendorID, req.Service, req.ScheduledAt, req.Notes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(booking); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Bookings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	phone := r.URL.Query().Get("phone")
	bookings := h.svc.BookingsByPhone(phone)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(bookings); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) UpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	if _, err := h.requireAuth(r, models.RoleVendor, models.RoleAdmin); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		BookingID string               `json:"booking_id"`
		Status    models.BookingStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.BookingID == "" || req.Status == "" {
		http.Error(w, "booking_id and status are required", http.StatusBadRequest)
		return
	}

	booking, err := h.svc.UpdateBookingStatus(req.BookingID, req.Status)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(booking); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) CreateReminder(w http.ResponseWriter, r *http.Request) {
	if _, err := h.requireAuth(r, models.RoleVendor, models.RoleAdmin); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		BookingID string `json:"booking_id"`
		Channel   string `json:"channel"`
		Message   string `json:"message"`
		SendAt    string `json:"send_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.BookingID == "" {
		http.Error(w, "booking_id is required", http.StatusBadRequest)
		return
	}
	if req.Channel == "" {
		req.Channel = "whatsapp"
	}
	reminder := h.svc.CreateReminder(req.BookingID, req.Channel, req.Message, req.SendAt)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(reminder); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	vendors := h.svc.Vendors()
	products := h.svc.Products()
	bookings := h.svc.BookingsByPhone("")
	verified := 0
	for _, v := range vendors {
		if v.Verified {
			verified++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"vendors_total":        len(vendors),
		"vendors_verified":     verified,
		"products_total":       len(products),
		"bookings_total":       len(bookings),
		"verification_rate_pc": strconv.FormatFloat((float64(verified)/float64(max(1, len(vendors))))*100, 'f', 1, 64),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func defaultString(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func saveUploadedFiles(r *http.Request, field, targetDir, mediaKind string) ([]string, error) {
	if r.MultipartForm == nil || r.MultipartForm.File == nil {
		return nil, nil
	}
	files := r.MultipartForm.File[field]
	if len(files) == 0 {
		return nil, nil
	}
	if len(files) > 10 {
		return nil, errors.New("too many files")
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(files))
	for _, fh := range files {
		if fh.Size > 25*1024*1024 {
			return nil, errors.New("file too large")
		}
		src, err := fh.Open()
		if err != nil {
			return nil, err
		}
		if err := validateUpload(fh, src, mediaKind); err != nil {
			_ = src.Close()
			return nil, err
		}
		if _, err := src.Seek(0, 0); err != nil {
			_ = src.Close()
			return nil, err
		}
		ext := filepath.Ext(fh.Filename)
		dstPath := filepath.Join(targetDir, uuid.NewString()+ext)
		dst, err := os.Create(dstPath)
		if err != nil {
			_ = src.Close()
			return nil, err
		}
		if _, err := io.Copy(dst, src); err != nil {
			_ = dst.Close()
			_ = src.Close()
			return nil, err
		}
		_ = dst.Close()
		_ = src.Close()
		paths = append(paths, "/"+filepath.ToSlash(dstPath))
	}
	return paths, nil
}

func validateUpload(fh *multipart.FileHeader, f multipart.File, mediaKind string) error {
	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	validExt := false
	allowed := map[string]bool{}

	switch mediaKind {
	case "image":
		allowed = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
		if strings.HasPrefix(contentType, "image/") {
			validExt = allowed[ext]
		}
	case "video":
		allowed = map[string]bool{".mp4": true, ".mov": true, ".webm": true}
		if strings.HasPrefix(contentType, "video/") || contentType == "application/octet-stream" {
			validExt = allowed[ext]
		}
	default:
		return errors.New("unsupported media kind")
	}
	if !validExt {
		return errors.New("unsupported media format")
	}
	if mt, _, err := mime.ParseMediaType(contentType); err == nil && mt == "application/x-msdownload" {
		return errors.New("unsafe file type")
	}
	return nil
}

func (h *Handler) requireAuth(r *http.Request, roles ...models.UserRole) (models.UserRole, error) {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(auth, "Bearer ") {
		return "", errors.New("missing bearer token")
	}
	token := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	claims, err := h.svc.ValidateToken(token)
	if err != nil {
		return "", errors.New("invalid auth token")
	}
	if len(roles) == 0 {
		return claims.Role, nil
	}
	for _, role := range roles {
		if claims.Role == role {
			return claims.Role, nil
		}
	}
	return "", errors.New("insufficient permissions")
}
