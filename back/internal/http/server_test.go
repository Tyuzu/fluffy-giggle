package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"base-backend/internal/auth"
	"base-backend/internal/chat"
	"base-backend/internal/config"
	baseStore "base-backend/internal/store"
)

type endpointUserStore struct {
	user baseStore.User
}

func (s *endpointUserStore) Create(_ context.Context, user baseStore.User) error {
	s.user = user
	return nil
}

func (s *endpointUserStore) FindByID(_ context.Context, id string) (baseStore.User, error) {
	if s.user.ID == "" || s.user.ID != id {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	return s.user, nil
}

func (s *endpointUserStore) FindByIdentifier(_ context.Context, identifier string) (baseStore.User, error) {
	if s.user.ID == "" || (s.user.Email != identifier && s.user.Username != identifier) {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	return s.user, nil
}

func (s *endpointUserStore) Update(_ context.Context, id, email, username, passwordHash string) (baseStore.User, error) {
	if s.user.ID != id {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	s.user = baseStore.User{ID: id, Email: email, Username: username, PasswordHash: passwordHash}
	return s.user, nil
}

func (s *endpointUserStore) Delete(_ context.Context, id string) error {
	if s.user.ID != id {
		return baseStore.ErrNotFound
	}
	s.user = baseStore.User{}
	return nil
}

type endpointRefreshStore struct {
	sessions map[string]baseStore.RefreshSession
}

func (s *endpointRefreshStore) Create(_ context.Context, key string, session baseStore.RefreshSession, _ time.Duration) error {
	if s.sessions == nil {
		s.sessions = make(map[string]baseStore.RefreshSession)
	}
	s.sessions[key] = session
	return nil
}

func (s *endpointRefreshStore) Get(_ context.Context, key string) (baseStore.RefreshSession, error) {
	session, ok := s.sessions[key]
	if !ok {
		return baseStore.RefreshSession{}, baseStore.ErrNotFound
	}
	return session, nil
}

func (s *endpointRefreshStore) Rotate(_ context.Context, oldKey, newKey string, session baseStore.RefreshSession, _ time.Duration) error {
	delete(s.sessions, oldKey)
	s.sessions[newKey] = session
	return nil
}

func (s *endpointRefreshStore) Delete(_ context.Context, key string) error {
	delete(s.sessions, key)
	return nil
}

func newEndpointServer() (*Server, *endpointUserStore) {
	users := &endpointUserStore{}
	refresh := &endpointRefreshStore{sessions: make(map[string]baseStore.RefreshSession)}
	cfg := config.Config{JWTSecret: []byte("endpoint-test-secret"), AccessTokenTTL: time.Minute, RefreshTokenTTL: time.Hour, SecureCookies: false}
	authService := auth.New(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, users, refresh)
	return New(cfg, authService, chat.New()), users
}

func performRequest(server *Server, method, path, body, bearer string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	return response
}

func decodeResponse[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, response.Body.String())
	}
	return value
}

func TestAuthAndProfileEndpoints(t *testing.T) {
	server, _ := newEndpointServer()

	signup := performRequest(server, http.MethodPost, "/api/auth/signup", `{"email":"user@example.com","username":"testuser","password":"password1"}`, "")
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup status=%d body=%s", signup.Code, signup.Body.String())
	}
	var signupBody struct {
		Token string    `json:"token"`
		User  auth.User `json:"user"`
	}
	signupBody = decodeResponse[struct {
		Token string    `json:"token"`
		User  auth.User `json:"user"`
	}](t, signup)
	if signupBody.Token == "" || signupBody.User.Email != "user@example.com" {
		t.Fatalf("unexpected signup response: %+v", signupBody)
	}

	me := performRequest(server, http.MethodGet, "/api/auth/me", "", signupBody.Token)
	if me.Code != http.StatusOK {
		t.Fatalf("me status=%d body=%s", me.Code, me.Body.String())
	}

	updated := performRequest(server, http.MethodPatch, "/api/auth/me", `{"email":"new@example.com","username":"newname","password":""}`, signupBody.Token)
	if updated.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updated.Code, updated.Body.String())
	}

	login := performRequest(server, http.MethodPost, "/api/auth/login", `{"identifier":"new@example.com","password":"password1"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", login.Code, login.Body.String())
	}
	var loginBody struct {
		Token string `json:"token"`
	}
	loginBody = decodeResponse[struct {
		Token string `json:"token"`
	}](t, login)

	chatResponse := performRequest(server, http.MethodGet, "/api/chat/rooms/general/messages", "", loginBody.Token)
	if chatResponse.Code != http.StatusOK {
		t.Fatalf("chat status=%d body=%s", chatResponse.Code, chatResponse.Body.String())
	}

	var refreshRequest *http.Request
	_ = refreshRequest
	refreshResponse := httptest.NewRecorder()
	refreshRequest = httptest.NewRequest(http.MethodPost, "/api/auth/refresh", nil)
	for _, cookie := range signup.Result().Cookies() {
		if cookie.Name == refreshCookieName {
			refreshRequest.AddCookie(cookie)
		}
	}
	server.Handler().ServeHTTP(refreshResponse, refreshRequest)
	if refreshResponse.Code != http.StatusOK {
		t.Fatalf("refresh status=%d body=%s", refreshResponse.Code, refreshResponse.Body.String())
	}

	logout := performRequest(server, http.MethodPost, "/api/auth/logout", "", loginBody.Token)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout status=%d body=%s", logout.Code, logout.Body.String())
	}

	deleted := performRequest(server, http.MethodDelete, "/api/auth/me", "", loginBody.Token)
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}

	missingMe := performRequest(server, http.MethodGet, "/api/auth/me", "", loginBody.Token)
	if missingMe.Code != http.StatusUnauthorized {
		t.Fatalf("deleted me status=%d body=%s", missingMe.Code, missingMe.Body.String())
	}
}

func TestUnauthorizedAndInvalidEndpoints(t *testing.T) {
	server, _ := newEndpointServer()

	if response := performRequest(server, http.MethodGet, "/api/auth/me", "", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized me status=%d", response.Code)
	}
	if response := performRequest(server, http.MethodGet, "/api/chat/rooms/general/messages", "", ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized chat status=%d", response.Code)
	}
	if response := performRequest(server, http.MethodPost, "/api/auth/login", `{"identifier":"","password":""}`, ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("invalid login status=%d", response.Code)
	}
	if response := performRequest(server, http.MethodPatch, "/api/auth/me", `{"email":"","username":"x","password":"short"}`, "missing-token"); response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized update status=%d", response.Code)
	}
}

func TestPublicProfileEndpoint(t *testing.T) {
	server, _ := newEndpointServer()

	signup := performRequest(server, http.MethodPost, "/api/auth/signup", `{"email":"person@example.com","username":"person","password":"password1"}`, "")
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup status=%d body=%s", signup.Code, signup.Body.String())
	}

	var signupBody struct {
		Token string    `json:"token"`
		User  auth.User `json:"user"`
	}
	signupBody = decodeResponse[struct {
		Token string    `json:"token"`
		User  auth.User `json:"user"`
	}](t, signup)

	profile := performRequest(server, http.MethodGet, "/api/users/"+signupBody.User.ID+"/profile", "", signupBody.Token)
	if profile.Code != http.StatusOK {
		t.Fatalf("public profile status=%d body=%s", profile.Code, profile.Body.String())
	}
	if strings.Contains(profile.Body.String(), "person@example.com") {
		t.Fatal("public profile leaked email address")
	}

	missing := performRequest(server, http.MethodGet, "/api/users/missing/profile", "", signupBody.Token)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing profile status=%d body=%s", missing.Code, missing.Body.String())
	}
}
