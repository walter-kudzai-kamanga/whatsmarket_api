package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"whatsmarket/internal/models"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.MaxConnIdleTime = 10 * time.Minute
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Seed() {}

func (s *Store) Vendors() []models.Vendor {
	rows, err := s.pool.Query(context.Background(), `SELECT id, name, type, phone, city, suburb, address, lat, lng, verified, rating, badge FROM vendors`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var vendors []models.Vendor
	for rows.Next() {
		var v models.Vendor
		if err := rows.Scan(&v.ID, &v.Name, &v.Type, &v.Phone, &v.City, &v.Suburb, &v.Address, &v.Lat, &v.Lng, &v.Verified, &v.Rating, &v.Badge); err == nil {
			vendors = append(vendors, v)
		}
	}
	return vendors
}

func (s *Store) Products() []models.Product {
	rows, err := s.pool.Query(context.Background(), `SELECT id, vendor_id, name, category, price, currency, city, suburb, address, lat, lng, in_stock, direction, images, videos FROM products`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.VendorID, &p.Name, &p.Category, &p.Price, &p.Currency, &p.City, &p.Suburb, &p.Address, &p.Lat, &p.Lng, &p.InStock, &p.Direction, &p.Images, &p.Videos); err == nil {
			products = append(products, p)
		}
	}
	return products
}

func (s *Store) VendorByID(id string) (models.Vendor, bool) {
	var v models.Vendor
	err := s.pool.QueryRow(context.Background(), `SELECT id, name, type, phone, city, suburb, address, lat, lng, verified, rating, badge FROM vendors WHERE id=$1`, id).
		Scan(&v.ID, &v.Name, &v.Type, &v.Phone, &v.City, &v.Suburb, &v.Address, &v.Lat, &v.Lng, &v.Verified, &v.Rating, &v.Badge)
	if err != nil {
		return models.Vendor{}, false
	}
	return v, true
}

func (s *Store) SaveVendor(v models.Vendor) models.Vendor {
	if v.ID == "" {
		v.ID = uuid.NewString()
	}
	_, _ = s.pool.Exec(context.Background(), `INSERT INTO vendors (id, name, type, phone, city, suburb, address, lat, lng, verified, rating, badge) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		v.ID, v.Name, v.Type, v.Phone, v.City, v.Suburb, v.Address, v.Lat, v.Lng, v.Verified, v.Rating, v.Badge)
	return v
}

func (s *Store) SaveProduct(p models.Product) models.Product {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	_, _ = s.pool.Exec(context.Background(), `INSERT INTO products (id, vendor_id, name, category, price, currency, city, suburb, address, lat, lng, in_stock, direction, images, videos) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		p.ID, p.VendorID, p.Name, p.Category, p.Price, p.Currency, p.City, p.Suburb, p.Address, p.Lat, p.Lng, p.InStock, p.Direction, p.Images, p.Videos)
	return p
}

func (s *Store) SaveBooking(b models.Booking) models.Booking {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	if b.Status == "" {
		b.Status = models.BookingPending
	}
	if b.ScheduledAt == "" {
		b.ScheduledAt = time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	}
	_, _ = s.pool.Exec(context.Background(), `INSERT INTO bookings (id, user_phone, vendor_id, service, status, scheduled_at, notes) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		b.ID, b.UserPhone, b.VendorID, b.Service, string(b.Status), b.ScheduledAt, b.Notes)
	return b
}

func (s *Store) Bookings() []models.Booking {
	rows, err := s.pool.Query(context.Background(), `SELECT id, user_phone, vendor_id, service, status, scheduled_at, notes FROM bookings`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		var status string
		if err := rows.Scan(&b.ID, &b.UserPhone, &b.VendorID, &b.Service, &status, &b.ScheduledAt, &b.Notes); err == nil {
			b.Status = models.BookingStatus(status)
			bookings = append(bookings, b)
		}
	}
	return bookings
}

func (s *Store) UpdateBookingStatus(id string, status models.BookingStatus) (models.Booking, bool) {
	_, err := s.pool.Exec(context.Background(), `UPDATE bookings SET status=$1 WHERE id=$2`, string(status), id)
	if err != nil {
		return models.Booking{}, false
	}
	for _, b := range s.Bookings() {
		if b.ID == id {
			return b, true
		}
	}
	return models.Booking{}, false
}

func (s *Store) SaveReminder(r models.Reminder) models.Reminder {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	_, _ = s.pool.Exec(context.Background(), `INSERT INTO reminders (id, booking_id, channel, message, send_at) VALUES ($1,$2,$3,$4,$5)`,
		r.ID, r.BookingID, r.Channel, r.Message, r.SendAt)
	return r
}

func (s *Store) SaveUser(u models.User) (models.User, error) {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	cmd, err := s.pool.Exec(context.Background(), `INSERT INTO users (id, name, phone, email, password_hash, role) VALUES ($1,$2,$3,$4,$5,$6)`,
		u.ID, u.Name, u.Phone, u.Email, u.PasswordHash, string(u.Role))
	if err != nil {
		return models.User{}, err
	}
	if cmd.RowsAffected() == 0 {
		return models.User{}, errors.New("failed to create user")
	}
	return u, nil
}

func (s *Store) UserByPhone(phone string) (models.User, bool) {
	var u models.User
	var role string
	err := s.pool.QueryRow(context.Background(), `SELECT id, name, phone, email, password_hash, role FROM users WHERE phone=$1`, phone).
		Scan(&u.ID, &u.Name, &u.Phone, &u.Email, &u.PasswordHash, &role)
	if err != nil {
		return models.User{}, false
	}
	u.Role = models.UserRole(role)
	return u, true
}
