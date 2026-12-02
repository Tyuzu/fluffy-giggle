package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	baseStore "base-backend/internal/store"
)

type mockUserStore struct {
	user baseStore.User
}

func (m *mockUserStore) Create(_ context.Context, user baseStore.User) error {
	m.user = user
	return nil
}
func (m *mockUserStore) FindByID(_ context.Context, _ string) (baseStore.User, error) {
	if m.user.ID == "" {
		return baseStore.User{}, baseStore.ErrNotFound
	}
	return m.user, nil
}
func (m *mockUserStore) FindByIdentifier(_ context.Context, _ string) (baseStore.User, error) {
	return m.user, nil
}
func (m *mockUserStore) Update(_ context.Context, id, email, username, passwordHash string) (baseStore.User, error) {
	m.user = baseStore.User{ID: id, Email: email, Username: username, PasswordHash: passwordHash}
	return m.user, nil
}
func (m *mockUserStore) Delete(_ context.Context, _ string) error {
	m.user = baseStore.User{}
	return nil
}

type mockRefreshStore struct{}

func (*mockRefreshStore) Create(context.Context, string, baseStore.RefreshSession, time.Duration) error {
	return nil
}
func (*mockRefreshStore) Get(context.Context, string) (baseStore.RefreshSession, error) {
	return baseStore.RefreshSession{}, baseStore.ErrNotFound
}
func (*mockRefreshStore) Rotate(context.Context, string, string, baseStore.RefreshSession, time.Duration) error {
	return nil
}
func (*mockRefreshStore) Delete(context.Context, string) error { return nil }

func newProfileTestService() (*Service, *mockUserStore) {
	users := &mockUserStore{}
	service := New([]byte("test-secret"), time.Minute, time.Hour, users, &mockRefreshStore{})
	return service, users
}

func TestGetProfile(t *testing.T) {
	service, users := newProfileTestService()
	users.user = baseStore.User{ID: "1", Email: "old@example.com", Username: "oldname", PasswordHash: "hash"}

	profile, err := service.GetProfile(context.Background(), "oldname")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Email != "old@example.com" || profile.Username != "oldname" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
}

func TestUpdateProfile(t *testing.T) {
	service, users := newProfileTestService()
	users.user = baseStore.User{ID: "1", Email: "old@example.com", Username: "oldname", PasswordHash: "hash"}

	profile, err := service.UpdateProfile(context.Background(), "1", " new@example.com ", " newname ", "")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Email != "new@example.com" || profile.Username != "newname" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
}

func TestUpdateProfileRejectsInvalidFields(t *testing.T) {
	service, users := newProfileTestService()
	users.user = baseStore.User{ID: "1", Email: "old@example.com", Username: "oldname", PasswordHash: "hash"}

	_, err := service.UpdateProfile(context.Background(), "1", "", "x", "short")
	if !errors.Is(err, ErrInvalidProfile) {
		t.Fatalf("expected ErrInvalidProfile, got %v", err)
	}
}

func TestUpdateProfilePassword(t *testing.T) {
	service, users := newProfileTestService()
	users.user = baseStore.User{ID: "1", Email: "old@example.com", Username: "oldname", PasswordHash: "hash"}

	_, err := service.UpdateProfile(context.Background(), "1", "new@example.com", "newname", "new-password")
	if err != nil {
		t.Fatal(err)
	}
	if users.user.PasswordHash == "hash" || users.user.PasswordHash == "" {
		t.Fatal("password hash was not updated")
	}
}

func TestDeleteProfile(t *testing.T) {
	service, users := newProfileTestService()
	users.user = baseStore.User{ID: "1", Email: "old@example.com", Username: "oldname", PasswordHash: "hash"}

	if err := service.DeleteProfile(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
	if users.user.ID != "" {
		t.Fatal("profile was not deleted")
	}
}
