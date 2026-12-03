package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
)

func (s *Server) routesMarketplace() {
	s.router.GET("/api/marketplace/merchandise", s.requireAuth(s.listMerchandise))
	s.router.POST("/api/marketplace/merchandise", s.requireAuth(s.createMerchandise))
	s.router.PATCH("/api/marketplace/merchandise/:id", s.requireAuth(s.updateMerchandise))
	s.router.DELETE("/api/marketplace/merchandise/:id", s.requireAuth(s.deleteMerchandise))
	s.router.GET("/api/events", s.requireAuth(s.listEvents))
	s.router.POST("/api/events", s.requireAuth(s.createEvent))
	s.router.PATCH("/api/events/:id", s.requireAuth(s.updateEvent))
	s.router.DELETE("/api/events/:id", s.requireAuth(s.deleteEvent))
	s.router.GET("/api/events/:id/tickets", s.requireAuth(s.listTickets))
	s.router.POST("/api/events/:id/tickets", s.requireAuth(s.createTicketType))
	s.router.POST("/api/checkout", s.requireAuth(s.createCheckout))
	s.router.GET("/api/purchases", s.requireAuth(s.myPurchases))
	s.router.POST("/api/webhooks/stripe", s.stripeWebhook)
	s.router.GET("/api/live", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		s.live.serve(w, r)
	})
	s.router.GET("/api/events/:id/merchandise", s.requireAuth(s.listEventMerchandise))
	s.router.POST("/api/events/:id/merchandise", s.requireAuth(s.createEventMerchandise))
}

func (s *Server) currentUserID(r *http.Request) (string, bool) {
	user, err := s.authFromRequest(r)
	if err != nil {
		return "", false
	}
	return user.ID, true
}

func (s *Server) listMerchandise(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if s.marketplace == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return
	}
	items, err := s.marketplace.ListMerchandise(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load merchandise")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createMerchandise(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		EntityType  string `json:"entityType"`
		EntityID    string `json:"entityId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Currency    string `json:"currency"`
		ImageURL    string `json:"imageUrl"`
		PriceCents  int    `json:"priceCents"`
		Inventory   int    `json:"inventory"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Currency == "" {
		body.Currency = "usd"
	}
	if body.EntityType == "" {
		body.EntityType = "standalone"
	}
	item, err := s.marketplace.CreateMerchandise(r.Context(), userID, body.EntityType, body.EntityID, body.Name, body.Description, body.Currency, body.ImageURL, body.PriceCents, body.Inventory)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.live.broadcast("merchandise.created", item)
	writeJSON(w, http.StatusCreated, map[string]any{"item": item})
}

func (s *Server) updateMerchandise(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Currency    string `json:"currency"`
		ImageURL    string `json:"imageUrl"`
		PriceCents  int    `json:"priceCents"`
		Inventory   int    `json:"inventory"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Currency == "" {
		body.Currency = "usd"
	}
	item, err := s.marketplace.UpdateMerchandise(r.Context(), params.ByName("id"), userID, body.Name, body.Description, body.Currency, body.ImageURL, body.PriceCents, body.Inventory)
	if err != nil {
		writeError(w, http.StatusNotFound, "merchandise not found")
		return
	}
	s.live.broadcast("merchandise.updated", item)
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (s *Server) deleteMerchandise(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	if err := s.marketplace.DeleteMerchandise(r.Context(), params.ByName("id"), userID); err != nil {
		writeError(w, http.StatusNotFound, "merchandise not found")
		return
	}
	s.live.broadcast("merchandise.deleted", map[string]string{"id": params.ByName("id")})
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) listEvents(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	items, err := s.marketplace.ListEvents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load events")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createEvent(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Venue       string    `json:"venue"`
		ImageURL    string    `json:"imageUrl"`
		StartsAt    time.Time `json:"startsAt"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	item, err := s.marketplace.CreateEvent(r.Context(), userID, body.Title, body.Description, body.Venue, body.ImageURL, body.StartsAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.live.broadcast("event.created", item)
	writeJSON(w, http.StatusCreated, map[string]any{"item": item})
}

func (s *Server) updateEvent(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Venue       string    `json:"venue"`
		ImageURL    string    `json:"imageUrl"`
		StartsAt    time.Time `json:"startsAt"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	item, err := s.marketplace.UpdateEvent(r.Context(), params.ByName("id"), userID, body.Title, body.Description, body.Venue, body.ImageURL, body.StartsAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	s.live.broadcast("event.updated", item)
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

func (s *Server) deleteEvent(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	if err := s.marketplace.DeleteEvent(r.Context(), params.ByName("id"), userID); err != nil {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	s.live.broadcast("event.deleted", map[string]string{"id": params.ByName("id")})
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) listTickets(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	items, err := s.marketplace.ListTickets(r.Context(), params.ByName("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tickets")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createTicketType(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		Name       string `json:"name"`
		Currency   string `json:"currency"`
		PriceCents int    `json:"priceCents"`
		Inventory  int    `json:"inventory"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Currency == "" {
		body.Currency = "usd"
	}
	item, err := s.marketplace.CreateTicketType(r.Context(), params.ByName("id"), userID, body.Name, body.Currency, body.PriceCents, body.Inventory)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.live.broadcast("ticket.created", item)
	writeJSON(w, http.StatusCreated, map[string]any{"item": item})
}

func (s *Server) createCheckout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		ItemType string `json:"itemType"`
		ItemID   string `json:"itemId"`
		Quantity int    `json:"quantity"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "invalid quantity")
		return
	}
	if body.Quantity > 100 {
		writeError(w, http.StatusBadRequest, "quantity exceeds limit")
		return
	}
	var name, currency string
	var unitCents int
	switch body.ItemType {
	case "merchandise":
		item, err := s.marketplace.GetMerchandise(r.Context(), body.ItemID)
		if err != nil || item.Inventory < body.Quantity {
			writeError(w, http.StatusConflict, "item unavailable")
			return
		}
		name, currency, unitCents = item.Name, strings.ToLower(item.Currency), item.PriceCents
	case "ticket":
		item, err := s.marketplace.GetTicketType(r.Context(), body.ItemID)
		if err != nil || item.Inventory < body.Quantity {
			writeError(w, http.StatusConflict, "ticket unavailable")
			return
		}
		name, currency, unitCents = item.Name, strings.ToLower(item.Currency), item.PriceCents
	default:
		writeError(w, http.StatusBadRequest, "invalid item type")
		return
	}
	if unitCents < 50 {
		writeError(w, http.StatusBadRequest, "price must be at least 50 cents")
		return
	}
	if len(currency) != 3 {
		writeError(w, http.StatusBadRequest, "invalid currency")
		return
	}
	if s.config.StripeSecretKey == "" {
		writeError(w, http.StatusServiceUnavailable, "Stripe is not configured")
		return
	}
	frontendURL := strings.TrimRight(s.config.FrontendURL, "/")
	values := url.Values{
		"mode": {"payment"}, "success_url": {frontendURL + "/purchases?checkout=success&session_id={CHECKOUT_SESSION_ID}"}, "cancel_url": {frontendURL + "/purchases?checkout=cancelled"},
		"line_items[0][quantity]": {strconv.Itoa(body.Quantity)}, "line_items[0][price_data][currency]": {currency}, "line_items[0][price_data][unit_amount]": {strconv.Itoa(unitCents)}, "line_items[0][price_data][product_data][name]": {name},
		"client_reference_id": {userID}, "metadata[user_id]": {userID}, "metadata[item_type]": {body.ItemType}, "metadata[item_id]": {body.ItemID}, "metadata[quantity]": {strconv.Itoa(body.Quantity)},
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(values.Encode()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create checkout")
		return
	}
	req.Header.Set("Authorization", "Bearer "+s.config.StripeSecretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if s.config.StripeAPIVersion != "" {
		req.Header.Set("Stripe-Version", s.config.StripeAPIVersion)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not start checkout")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var stripeError struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&stripeError)
		message := "could not start checkout"
		if stripeError.Error.Message != "" {
			message = stripeError.Error.Message
		}
		writeError(w, http.StatusBadGateway, message)
		return
	}
	var session struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil || session.ID == "" {
		writeError(w, http.StatusBadGateway, "could not start checkout")
		return
	}
	_, err = s.marketplace.CreatePurchase(r.Context(), userID, body.ItemType, body.ItemID, session.ID, body.Quantity, unitCents*body.Quantity, currency)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record purchase")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"url": session.URL, "id": session.ID})
}

func (s *Server) myPurchases(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	items, err := s.marketplace.MyPurchases(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load purchases")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func verifyStripeSignature(payload []byte, signature, secret string) bool {
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(signature, ",") {
		pair := strings.SplitN(part, "=", 2)
		if len(pair) != 2 {
			continue
		}
		if pair[0] == "t" {
			timestamp = pair[1]
		}
		if pair[0] == "v1" {
			signatures = append(signatures, pair[1])
		}
	}
	if timestamp == "" || len(signatures) == 0 {
		return false
	}
	var unix int64
	if _, err := fmt.Sscanf(timestamp, "%d", &unix); err != nil {
		return false
	}
	age := time.Since(time.Unix(unix, 0))
	if age < -5*time.Minute || age > 30*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(payload)
	expected := mac.Sum(nil)
	for _, value := range signatures {
		got, err := hex.DecodeString(value)
		if err == nil && hmac.Equal(got, expected) {
			return true
		}
	}
	return false
}

func (s *Server) stripeWebhook(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if s.config.StripeWebhookSecret == "" || !verifyStripeSignature(payload, r.Header.Get("Stripe-Signature"), s.config.StripeWebhookSecret) {
		writeError(w, http.StatusBadRequest, "invalid Stripe signature")
		return
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			Object map[string]any `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if event.Type == "checkout.session.completed" {
		if sessionID, ok := event.Data.Object["id"].(string); ok {
			if err := s.marketplace.CompletePurchase(r.Context(), sessionID); err != nil {
				writeError(w, http.StatusConflict, "could not complete purchase")
				return
			}
			s.live.broadcast("purchase.completed", map[string]string{"stripeSessionId": sessionID})
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) listEventMerchandise(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	items, err := s.marketplace.ListEntityMerchandise(r.Context(), "event", params.ByName("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load event merchandise")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) createEventMerchandise(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID, ok := s.currentUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Currency    string `json:"currency"`
		ImageURL    string `json:"imageUrl"`
		PriceCents  int    `json:"priceCents"`
		Inventory   int    `json:"inventory"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Currency == "" {
		body.Currency = "usd"
	}
	item, err := s.marketplace.CreateEntityMerchandise(r.Context(), "event", params.ByName("id"), userID, body.Name, body.Description, body.Currency, body.ImageURL, body.PriceCents, body.Inventory)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.live.broadcast("merchandise.created", item)
	writeJSON(w, http.StatusCreated, map[string]any{"item": item})
}
