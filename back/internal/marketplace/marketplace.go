package marketplace

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

var ErrNotFound = errors.New("record not found")
var ErrInvalid = errors.New("invalid marketplace fields")

type Merchandise struct {
	ID          string    `json:"id"`
	SellerID    string    `json:"sellerId"`
	EntityType  string    `json:"entityType"`
	EntityID    string    `json:"entityId,omitempty"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Currency    string    `json:"currency"`
	ImageURL    string    `json:"imageUrl"`
	Status      string    `json:"status"`
	PriceCents  int       `json:"priceCents"`
	Inventory   int       `json:"inventory"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
type Event struct {
	ID          string    `json:"id"`
	OrganizerID string    `json:"organizerId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Venue       string    `json:"venue"`
	ImageURL    string    `json:"imageUrl"`
	Status      string    `json:"status"`
	StartsAt    time.Time `json:"startsAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
type TicketType struct {
	ID         string    `json:"id"`
	EventID    string    `json:"eventId"`
	Name       string    `json:"name"`
	Currency   string    `json:"currency"`
	Status     string    `json:"status"`
	PriceCents int       `json:"priceCents"`
	Inventory  int       `json:"inventory"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
type Purchase struct {
	ID              string    `json:"id"`
	BuyerID         string    `json:"buyerId"`
	ItemType        string    `json:"itemType"`
	ItemID          string    `json:"itemId"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	StripeSessionID string    `json:"stripeSessionId"`
	Quantity        int       `json:"quantity"`
	AmountCents     int       `json:"amountCents"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type Service struct{ db *sql.DB }

func New(db *sql.DB) *Service { return &Service{db: db} }
func newID(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func (s *Service) ListMerchandise(ctx context.Context) ([]Merchandise, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,seller_id,entity_type,COALESCE(entity_id,''),name,description,price_cents,currency,inventory,image_url,status,created_at,updated_at FROM merchandise WHERE status='active' ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Merchandise
	for rows.Next() {
		var v Merchandise
		if err := rows.Scan(&v.ID, &v.SellerID, &v.EntityType, &v.EntityID, &v.Name, &v.Description, &v.PriceCents, &v.Currency, &v.Inventory, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Service) CreateMerchandise(ctx context.Context, seller, entityType, entityID, name, description, currency, imageURL string, priceCents, inventory int) (Merchandise, error) {
	if name == "" || priceCents < 0 || inventory < 0 {
		return Merchandise{}, ErrInvalid
	}
	if entityType == "" {
		entityType = "standalone"
	}
	if entityType != "standalone" && entityID == "" {
		return Merchandise{}, ErrInvalid
	}
	if entityType == "standalone" {
		entityID = ""
	}
	id := newID("m_")
	now := time.Now()
	var dbEntityID any
	if entityID != "" {
		dbEntityID = entityID
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO merchandise(id,seller_id,entity_type,entity_id,name,description,price_cents,currency,inventory,image_url,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'active',$11,$11)`, id, seller, entityType, dbEntityID, name, description, priceCents, currency, inventory, imageURL, now)
	if err != nil {
		return Merchandise{}, err
	}
	return Merchandise{ID: id, SellerID: seller, EntityType: entityType, EntityID: entityID, Name: name, Description: description, PriceCents: priceCents, Currency: currency, Inventory: inventory, ImageURL: imageURL, Status: "active", CreatedAt: now, UpdatedAt: now}, nil
}
func (s *Service) UpdateMerchandise(ctx context.Context, id, seller, name, description, currency, imageURL string, priceCents, inventory int) (Merchandise, error) {
	if name == "" || priceCents < 0 || inventory < 0 {
		return Merchandise{}, ErrInvalid
	}
	now := time.Now()
	var v Merchandise
	err := s.db.QueryRowContext(ctx, `UPDATE merchandise SET name=$3,description=$4,price_cents=$5,currency=$6,inventory=$7,image_url=$8,status='active',updated_at=$9 WHERE id=$1 AND seller_id=$2 RETURNING id,seller_id,entity_type,COALESCE(entity_id,''),name,description,price_cents,currency,inventory,image_url,status,created_at,updated_at`, id, seller, name, description, priceCents, currency, inventory, imageURL, now).Scan(&v.ID, &v.SellerID, &v.EntityType, &v.EntityID, &v.Name, &v.Description, &v.PriceCents, &v.Currency, &v.Inventory, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Merchandise{}, ErrNotFound
	}
	return v, err
}
func (s *Service) DeleteMerchandise(ctx context.Context, id, seller string) error {
	tag, err := s.db.ExecContext(ctx, `UPDATE merchandise SET status='deleted',updated_at=NOW() WHERE id=$1 AND seller_id=$2`, id, seller)
	if err != nil {
		return err
	}
	n, _ := tag.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListEvents(ctx context.Context) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,organizer_id,title,description,venue,starts_at,image_url,status,created_at,updated_at FROM events WHERE status='active' ORDER BY starts_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var v Event
		if err := rows.Scan(&v.ID, &v.OrganizerID, &v.Title, &v.Description, &v.Venue, &v.StartsAt, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Service) CreateEvent(ctx context.Context, organizer, title, description, venue, imageURL string, startsAt time.Time) (Event, error) {
	if title == "" || startsAt.IsZero() {
		return Event{}, ErrInvalid
	}
	id := newID("e_")
	now := time.Now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO events(id,organizer_id,title,description,venue,starts_at,image_url,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,'active',$8,$8)`, id, organizer, title, description, venue, startsAt, imageURL, now)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: id, OrganizerID: organizer, Title: title, Description: description, Venue: venue, StartsAt: startsAt, ImageURL: imageURL, Status: "active", CreatedAt: now, UpdatedAt: now}, nil
}
func (s *Service) UpdateEvent(ctx context.Context, id, organizer, title, description, venue, imageURL string, startsAt time.Time) (Event, error) {
	if title == "" || startsAt.IsZero() {
		return Event{}, ErrInvalid
	}
	var v Event
	err := s.db.QueryRowContext(ctx, `UPDATE events SET title=$3,description=$4,venue=$5,starts_at=$6,image_url=$7,updated_at=NOW() WHERE id=$1 AND organizer_id=$2 RETURNING id,organizer_id,title,description,venue,starts_at,image_url,status,created_at,updated_at`, id, organizer, title, description, venue, startsAt, imageURL).Scan(&v.ID, &v.OrganizerID, &v.Title, &v.Description, &v.Venue, &v.StartsAt, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Event{}, ErrNotFound
	}
	return v, err
}
func (s *Service) DeleteEvent(ctx context.Context, id, organizer string) error {
	tag, err := s.db.ExecContext(ctx, `UPDATE events SET status='deleted',updated_at=NOW() WHERE id=$1 AND organizer_id=$2`, id, organizer)
	if err != nil {
		return err
	}
	n, _ := tag.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListTickets(ctx context.Context, eventID string) ([]TicketType, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,event_id,name,price_cents,currency,inventory,status,created_at,updated_at FROM ticket_types WHERE event_id=$1 AND status='active' ORDER BY price_cents`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TicketType
	for rows.Next() {
		var v TicketType
		if err := rows.Scan(&v.ID, &v.EventID, &v.Name, &v.PriceCents, &v.Currency, &v.Inventory, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Service) CreateTicketType(ctx context.Context, eventID, organizer, name, currency string, priceCents, inventory int) (TicketType, error) {
	if name == "" || priceCents < 0 || inventory < 0 {
		return TicketType{}, ErrInvalid
	}
	var owns bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM events WHERE id=$1 AND organizer_id=$2 AND status='active')`, eventID, organizer).Scan(&owns); err != nil {
		return TicketType{}, err
	}
	if !owns {
		return TicketType{}, ErrNotFound
	}
	id := newID("t_")
	now := time.Now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO ticket_types(id,event_id,name,price_cents,currency,inventory,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,'active',$7,$7)`, id, eventID, name, priceCents, currency, inventory, now)
	if err != nil {
		return TicketType{}, err
	}
	return TicketType{ID: id, EventID: eventID, Name: name, PriceCents: priceCents, Currency: currency, Inventory: inventory, Status: "active", CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Service) CreatePurchase(ctx context.Context, buyer, itemType, itemID, stripeSessionID string, quantity, amountCents int, currency string) (Purchase, error) {
	if quantity < 1 || amountCents < 0 {
		return Purchase{}, ErrInvalid
	}
	id := newID("p_")
	now := time.Now()
	_, err := s.db.ExecContext(ctx, `INSERT INTO purchases(id,buyer_id,item_type,item_id,quantity,amount_cents,currency,stripe_session_id,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'pending',$9,$9)`, id, buyer, itemType, itemID, quantity, amountCents, currency, stripeSessionID, now)
	if err != nil {
		return Purchase{}, err
	}
	return Purchase{ID: id, BuyerID: buyer, ItemType: itemType, ItemID: itemID, Quantity: quantity, AmountCents: amountCents, Currency: currency, StripeSessionID: stripeSessionID, Status: "pending", CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Service) CompletePurchase(ctx context.Context, stripeSessionID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id, itemType, itemID, status string
	var quantity int
	if err := tx.QueryRowContext(ctx, `SELECT id,item_type,item_id,quantity,status FROM purchases WHERE stripe_session_id=$1 FOR UPDATE`, stripeSessionID).Scan(&id, &itemType, &itemID, &quantity, &status); err != nil {
		return err
	}
	if status == "paid" {
		return tx.Commit()
	}
	if itemType == "merchandise" {
		tag, err := tx.ExecContext(ctx, `UPDATE merchandise SET inventory=inventory-$1,updated_at=NOW() WHERE id=$2 AND inventory>=($1) AND status='active'`, quantity, itemID)
		if err != nil {
			return err
		}
		n, _ := tag.RowsAffected()
		if n == 0 {
			return ErrInvalid
		}
	} else {
		tag, err := tx.ExecContext(ctx, `UPDATE ticket_types SET inventory=inventory-$1,updated_at=NOW() WHERE id=$2 AND inventory>=($1) AND status='active'`, quantity, itemID)
		if err != nil {
			return err
		}
		n, _ := tag.RowsAffected()
		if n == 0 {
			return ErrInvalid
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE purchases SET status='paid',updated_at=NOW() WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) MyPurchases(ctx context.Context, buyer string) ([]Purchase, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,buyer_id,item_type,item_id,quantity,amount_cents,currency,stripe_session_id,status,created_at,updated_at FROM purchases WHERE buyer_id=$1 ORDER BY created_at DESC`, buyer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Purchase
	for rows.Next() {
		var v Purchase
		if err := rows.Scan(&v.ID, &v.BuyerID, &v.ItemType, &v.ItemID, &v.Quantity, &v.AmountCents, &v.Currency, &v.StripeSessionID, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Service) GetMerchandise(ctx context.Context, id string) (Merchandise, error) {
	var v Merchandise
	err := s.db.QueryRowContext(ctx, `SELECT id,seller_id,entity_type,COALESCE(entity_id,''),name,description,price_cents,currency,inventory,image_url,status,created_at,updated_at FROM merchandise WHERE id=$1 AND status='active'`, id).Scan(&v.ID, &v.SellerID, &v.EntityType, &v.EntityID, &v.Name, &v.Description, &v.PriceCents, &v.Currency, &v.Inventory, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Merchandise{}, ErrNotFound
	}
	return v, err
}

func (s *Service) GetTicketType(ctx context.Context, id string) (TicketType, error) {
	var v TicketType
	err := s.db.QueryRowContext(ctx, `SELECT id,event_id,name,price_cents,currency,inventory,status,created_at,updated_at FROM ticket_types WHERE id=$1 AND status='active'`, id).Scan(&v.ID, &v.EventID, &v.Name, &v.PriceCents, &v.Currency, &v.Inventory, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketType{}, ErrNotFound
	}
	return v, err
}
func (s *Service) ListEntityMerchandise(ctx context.Context, entityType, entityID string) ([]Merchandise, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,seller_id,entity_type,COALESCE(entity_id,''),name,description,price_cents,currency,inventory,image_url,status,created_at,updated_at FROM merchandise WHERE status='active' AND entity_type=$1 AND entity_id=$2 ORDER BY created_at DESC`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Merchandise
	for rows.Next() {
		var v Merchandise
		if err := rows.Scan(&v.ID, &v.SellerID, &v.EntityType, &v.EntityID, &v.Name, &v.Description, &v.PriceCents, &v.Currency, &v.Inventory, &v.ImageURL, &v.Status, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Service) CreateEntityMerchandise(ctx context.Context, entityType, entityID, seller, name, description, currency, imageURL string, priceCents, inventory int) (Merchandise, error) {
	if entityType == "event" {
		var owns bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM events WHERE id=$1 AND organizer_id=$2 AND status='active')`, entityID, seller).Scan(&owns); err != nil {
			return Merchandise{}, err
		}
		if !owns {
			return Merchandise{}, ErrNotFound
		}
	}
	return s.CreateMerchandise(ctx, seller, entityType, entityID, name, description, currency, imageURL, priceCents, inventory)
}
