package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"base-backend/internal/auth"
	"base-backend/internal/chat"
	"base-backend/internal/config"
	"base-backend/internal/marketplace"
	baseStore "base-backend/internal/store"

	"github.com/julienschmidt/httprouter"
)

const (
	accessCookieName  = "access_token"
	refreshCookieName = "refresh_token"
)

type Server struct {
	router      *httprouter.Router
	auth        *auth.Service
	chat        *chat.Service
	config      config.Config
	marketplace *marketplace.Service
	live        *liveHub
}

func New(cfg config.Config, authService *auth.Service, chatService *chat.Service, marketServices ...*marketplace.Service) *Server {
	s := &Server{router: httprouter.New(), auth: authService, chat: chatService, config: cfg, live: newLiveHub()}
	if len(marketServices) > 0 {
		s.marketplace = marketServices[0]
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.cors(s.router) }

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := false
		for _, configured := range s.config.CORSOrigins {
			if configured == "*" || configured == origin {
				allowed = true
				break
			}
		}
		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	s.router.POST("/api/auth/signup", s.signup)
	s.router.POST("/api/auth/login", s.login)
	s.router.POST("/api/auth/refresh", s.refresh)
	s.router.POST("/api/auth/logout", s.logout)
	s.router.GET("/api/auth/me", s.requireAuth(s.me))
	s.router.GET("/api/users/:username/profile", s.requireAuth(s.publicProfile))
	s.router.PATCH("/api/auth/me", s.requireAuth(s.updateProfile))
	s.router.DELETE("/api/auth/me", s.requireAuth(s.deleteProfile))
	s.router.GET("/api/chat/rooms/:roomId/messages", s.requireAuth(s.messages))
	s.routesMarketplace()
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var input struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user, access, err := s.auth.Signup(r.Context(), input.Email, input.Username, input.Password)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	s.setAccessCookie(w, access)
	if err := s.setRefreshCookie(r.Context(), w, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create refresh token")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": access, "user": user})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var input struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user, access, err := s.auth.Login(r.Context(), input.Identifier, input.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	s.setAccessCookie(w, access)
	if err := s.setRefreshCookie(r.Context(), w, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create refresh token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": access, "user": user})
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "missing refresh token")
		return
	}
	user, access, nextRaw, err := s.auth.RotateRefreshToken(r.Context(), cookie.Value)
	if err != nil {
		s.clearSessionCookies(w)
		writeError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	s.setAccessCookie(w, access)
	s.setRefreshCookieValue(w, nextRaw)
	writeJSON(w, http.StatusOK, map[string]any{"token": access, "user": user})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		_ = s.auth.RevokeRefreshToken(r.Context(), cookie.Value)
	}
	s.clearSessionCookies(w)
	writeJSON(w, http.StatusOK, map[string]bool{"loggedOut": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	user, err := s.authFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	token := ""
	if header := r.Header.Get("Authorization"); header != "" {
		parts := strings.Fields(header)
		if len(parts) == 2 {
			token = parts[1]
		}
	} else if cookie, err := r.Cookie(accessCookieName); err == nil {
		token = cookie.Value
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (s *Server) messages(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	_ = r
	writeJSON(w, http.StatusOK, map[string]any{"messages": s.chat.Messages(params.ByName("roomId"))})
}

func (s *Server) requireAuth(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
		if _, err := s.authFromRequest(r); err != nil {
			writeError(w, http.StatusUnauthorized, "invalid session")
			return
		}
		next(w, r, params)
	}
}

func (s *Server) authFromRequest(r *http.Request) (*auth.User, error) {
	header := r.Header.Get("Authorization")
	parts := strings.Fields(header)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return s.auth.ValidateAccessToken(r.Context(), parts[1])
	}
	cookie, err := r.Cookie(accessCookieName)
	if err != nil {
		return nil, err
	}
	return s.auth.ValidateAccessToken(r.Context(), cookie.Value)
}

func (s *Server) setAccessCookie(w http.ResponseWriter, raw string) {
	http.SetCookie(w, &http.Cookie{
		Name:     accessCookieName,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.config.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(s.config.AccessTokenTTL),
		MaxAge:   int(s.config.AccessTokenTTL.Seconds()),
	})
}

func (s *Server) setRefreshCookie(ctx context.Context, w http.ResponseWriter, userID string) error {
	raw, err := s.auth.IssueRefreshToken(ctx, userID)
	if err != nil {
		return err
	}
	s.setRefreshCookieValue(w, raw)
	return nil
}

func (s *Server) setRefreshCookieValue(w http.ResponseWriter, raw string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    raw,
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   s.config.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(s.config.RefreshTokenTTL),
		MaxAge:   int(s.config.RefreshTokenTTL.Seconds()),
	})
}

func (s *Server) clearSessionCookies(w http.ResponseWriter) {
	expires := time.Unix(1, 0)
	for _, cookie := range []http.Cookie{
		{Name: accessCookieName, Path: "/", HttpOnly: true, Secure: s.config.SecureCookies, SameSite: http.SameSiteLaxMode, Expires: expires, MaxAge: -1},
		{Name: refreshCookieName, Path: "/api/auth", HttpOnly: true, Secure: s.config.SecureCookies, SameSite: http.SameSiteLaxMode, Expires: expires, MaxAge: -1},
	} {
		copied := cookie
		http.SetCookie(w, &copied)
	}
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	current, err := s.authFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	var input struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	updated, err := s.auth.UpdateProfile(r.Context(), current.ID, input.Email, input.Username, input.Password)
	if errors.Is(err, auth.ErrInvalidProfile) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}

func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	current, err := s.authFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	if err := s.auth.DeleteProfile(r.Context(), current.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		_ = s.auth.RevokeRefreshToken(r.Context(), cookie.Value)
	}
	s.clearSessionCookies(w)
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) publicProfile(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	user, err := s.auth.GetProfile(r.Context(), params.ByName("username"))
	if errors.Is(err, baseStore.ErrNotFound) {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": map[string]string{
		"id":       user.ID,
		"username": user.Username,
	}})
}

var _ = errors.Is
