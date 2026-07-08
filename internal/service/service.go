package service

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"whatsmarket/internal/models"
	"whatsmarket/internal/store"
)

type Service struct {
	store store.Store
	jwtSecret []byte
}

type AuthClaims struct {
	UserID string
	Phone  string
	Role   models.UserRole
}

func New(s store.Store, jwtSecret string) *Service {
	return &Service{store: s, jwtSecret: []byte(jwtSecret)}
}

func (s *Service) Vendors() []models.Vendor  { return s.store.Vendors() }
func (s *Service) Products() []models.Product { return s.store.Products() }

func (s *Service) RegisterUser(name, phone, email, password string, role models.UserRole) (models.User, string, error) {
	if phone == "" || password == "" || name == "" {
		return models.User{}, "", errors.New("name, phone and password are required")
	}
	if err := validatePasswordStrength(password); err != nil {
		return models.User{}, "", err
	}
	if role == "" {
		role = models.RoleCustomer
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, "", errors.New("failed to hash password")
	}
	user, err := s.store.SaveUser(models.User{
		Name: name, Phone: phone, Email: email, PasswordHash: string(hash), Role: role,
	})
	if err != nil {
		return models.User{}, "", err
	}
	token, err := s.issueToken(user)
	if err != nil {
		return models.User{}, "", err
	}
	return user, token, nil
}

func (s *Service) Login(phone, password string) (models.User, string, error) {
	user, ok := s.store.UserByPhone(phone)
	if !ok {
		return models.User{}, "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return models.User{}, "", errors.New("invalid credentials")
	}
	token, err := s.issueToken(user)
	if err != nil {
		return models.User{}, "", err
	}
	return user, token, nil
}

func (s *Service) issueToken(user models.User) (string, error) {
	if len(s.jwtSecret) == 0 {
		return "", errors.New("jwt secret is not configured")
	}
	claims := jwt.MapClaims{
		"sub":   user.ID,
		"phone": user.Phone,
		"role":  user.Role,
		"iss":   "whatsmarket-api",
		"aud":   "whatsmarket-clients",
		"exp":   time.Now().Add(12 * time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) ValidateToken(tokenString string) (AuthClaims, error) {
	if len(s.jwtSecret) == 0 {
		return AuthClaims{}, errors.New("jwt secret is not configured")
	}
	tok, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !tok.Valid {
		return AuthClaims{}, errors.New("invalid token")
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return AuthClaims{}, errors.New("invalid token claims")
	}
	sub, _ := claims["sub"].(string)
	phone, _ := claims["phone"].(string)
	roleRaw, _ := claims["role"].(string)
	if sub == "" || roleRaw == "" {
		return AuthClaims{}, errors.New("invalid token claims")
	}
	return AuthClaims{
		UserID: sub,
		Phone:  phone,
		Role:   models.UserRole(roleRaw),
	}, nil
}

func (s *Service) FilterVendors(serviceType, suburb string, verifiedOnly bool) []models.Vendor {
	all := s.Vendors()
	filtered := make([]models.Vendor, 0, len(all))
	for _, v := range all {
		if serviceType != "" && !strings.EqualFold(string(v.Type), serviceType) {
			continue
		}
		if suburb != "" && !strings.EqualFold(v.Suburb, suburb) {
			continue
		}
		if verifiedOnly && !v.Verified {
			continue
		}
		filtered = append(filtered, v)
	}
	return filtered
}

func (s *Service) RegisterVendor(v models.Vendor) models.Vendor {
	v = s.enrichVendorLocation(v)
	return s.store.SaveVendor(v)
}

func (s *Service) RegisterProduct(p models.Product) (models.Product, error) {
	if _, ok := s.store.VendorByID(p.VendorID); !ok {
		return models.Product{}, errors.New("vendor not found")
	}
	if p.Direction == "" {
		p.Direction = fmt.Sprintf("https://maps.google.com/?q=%f,%f", p.Lat, p.Lng)
	}
	return s.store.SaveProduct(p), nil
}

func (s *Service) VendorsNear(serviceType string, lat, lng, maxKM float64) []map[string]any {
	results := make([]map[string]any, 0)
	for _, v := range s.FilterVendors(serviceType, "", false) {
		distance := haversineKM(lat, lng, v.Lat, v.Lng)
		if maxKM > 0 && distance > maxKM {
			continue
		}
		results = append(results, map[string]any{
			"vendor":       v,
			"distance_km":  math.Round(distance*100) / 100,
			"direction_url": fmt.Sprintf("https://maps.google.com/?q=%f,%f", v.Lat, v.Lng),
		})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i]["distance_km"].(float64) < results[j]["distance_km"].(float64)
	})
	return results
}

func (s *Service) AvailableSlots(vendorID string) ([]string, error) {
	v, ok := s.store.VendorByID(vendorID)
	if !ok {
		return nil, errors.New("vendor not found")
	}
	return append([]string(nil), v.AvailableSlots...), nil
}

func (s *Service) FilterProducts(category, suburb string, inStockOnly bool) []models.Product {
	all := s.Products()
	filtered := make([]models.Product, 0, len(all))
	for _, p := range all {
		if category != "" && !strings.EqualFold(p.Category, category) {
			continue
		}
		if suburb != "" && !strings.EqualFold(p.Suburb, suburb) {
			continue
		}
		if inStockOnly && !p.InStock {
			continue
		}
		filtered = append(filtered, p)
	}
	return filtered
}

func (s *Service) CompareProducts(name string) []models.Product {
	if name == "" {
		return nil
	}
	matches := make([]models.Product, 0)
	for _, p := range s.Products() {
		if strings.Contains(strings.ToLower(p.Name), strings.ToLower(name)) {
			matches = append(matches, p)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Price < matches[j].Price
	})
	return matches
}

func (s *Service) CreateBooking(phone, vendorID, serviceName, scheduledAt, notes string) (models.Booking, error) {
	if _, ok := s.store.VendorByID(vendorID); !ok {
		return models.Booking{}, errors.New("vendor not found")
	}
	return s.store.SaveBooking(models.Booking{
		UserPhone: phone,
		VendorID:  vendorID,
		Service:   serviceName,
		Status:    models.BookingPending,
		ScheduledAt: scheduledAt,
		Notes: notes,
	}), nil
}

func (s *Service) BookingsByPhone(phone string) []models.Booking {
	all := s.store.Bookings()
	if phone == "" {
		return all
	}
	filtered := make([]models.Booking, 0, len(all))
	for _, b := range all {
		if strings.EqualFold(b.UserPhone, phone) {
			filtered = append(filtered, b)
		}
	}
	return filtered
}

func (s *Service) UpdateBookingStatus(id string, status models.BookingStatus) (models.Booking, error) {
	switch status {
	case models.BookingPending, models.BookingAccepted, models.BookingInProgress, models.BookingCompleted, models.BookingCancelled:
	default:
		return models.Booking{}, errors.New("invalid booking status")
	}
	b, ok := s.store.UpdateBookingStatus(id, status)
	if !ok {
		return models.Booking{}, errors.New("booking not found")
	}
	return b, nil
}

func (s *Service) CreateReminder(bookingID, channel, message, sendAt string) models.Reminder {
	return s.store.SaveReminder(models.Reminder{
		BookingID: bookingID,
		Channel:   channel,
		Message:   message,
		SendAt:    sendAt,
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

func (s *Service) SearchNearby(q string, lat, lng, maxKM float64) (vendors []models.Vendor, products []models.Product) {
	vendors, products = s.Search(q)
	filteredVendors := make([]models.Vendor, 0, len(vendors))
	for _, v := range vendors {
		if haversineKM(lat, lng, v.Lat, v.Lng) <= maxKM {
			filteredVendors = append(filteredVendors, v)
		}
	}
	filteredProducts := make([]models.Product, 0, len(products))
	for _, p := range products {
		if haversineKM(lat, lng, p.Lat, p.Lng) <= maxKM {
			filteredProducts = append(filteredProducts, p)
		}
	}
	return filteredVendors, filteredProducts
}

func (s *Service) ParseIntent(text string) map[string]string {
	t := strings.ToLower(strings.TrimSpace(text))
	intent := "search"
	serviceType := ""
	product := ""

	serviceHints := []string{"plumber", "electrician", "salon", "clinic"}
	for _, hint := range serviceHints {
		if strings.Contains(t, hint) {
			intent = "service_search"
			serviceType = hint
			break
		}
	}
	if strings.Contains(t, "book") {
		intent = "booking"
	}
	if strings.Contains(t, "compare") || strings.Contains(t, "price") {
		intent = "product_compare"
	}
	if intent == "product_compare" || (intent == "search" && strings.Contains(t, "charger")) {
		product = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(t, "compare", ""), "price", ""))
	}
	return map[string]string{
		"intent": intent, "service_type": serviceType, "product": product, "query": t,
	}
}

func (s *Service) enrichVendorLocation(v models.Vendor) models.Vendor {
	if v.Lat != 0 || v.Lng != 0 {
		return v
	}
	suburbCoords := map[string][2]float64{
		"avondale":   {-17.793, 31.049},
		"belvedere":  {-17.806, 31.032},
		"borrowdale": {-17.763, 31.093},
		"mutare cbd": {-18.970, 32.670},
		"bulawayo cbd": {-20.150, 28.580},
	}
	if c, ok := suburbCoords[strings.ToLower(strings.TrimSpace(v.Suburb))]; ok {
		v.Lat = c[0]
		v.Lng = c[1]
	}
	return v
}

func haversineKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0
	dLat := degToRad(lat2 - lat1)
	dLon := degToRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}

func degToRad(d float64) float64 {
	return d * math.Pi / 180
}

func validatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		return errors.New("password must include uppercase, lowercase, number and special character")
	}
	return nil
}
