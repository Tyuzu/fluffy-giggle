package redis

import (
	"context"
	"encoding/json"
	"time"

	baseStore "base-backend/internal/store"

	redis "github.com/redis/go-redis/v9"
)

type RefreshStore struct {
	client *redis.Client
	prefix string
}

func New(client *redis.Client) *RefreshStore {
	return &RefreshStore{client: client, prefix: "refresh:"}
}

func NewClient(addr, password string, database int) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: database})
}

func (s *RefreshStore) Create(ctx context.Context, key string, session baseStore.RefreshSession, ttl time.Duration) error {
	return s.set(ctx, key, session, ttl)
}

func (s *RefreshStore) Get(ctx context.Context, key string) (baseStore.RefreshSession, error) {
	raw, err := s.client.Get(ctx, s.prefix+key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return baseStore.RefreshSession{}, baseStore.ErrNotFound
		}
		return baseStore.RefreshSession{}, err
	}
	var session baseStore.RefreshSession
	if err := json.Unmarshal(raw, &session); err != nil {
		return baseStore.RefreshSession{}, err
	}
	return session, nil
}

func (s *RefreshStore) Rotate(ctx context.Context, oldKey, newKey string, session baseStore.RefreshSession, ttl time.Duration) error {
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, s.prefix+oldKey)
	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	pipe.Set(ctx, s.prefix+newKey, payload, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *RefreshStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, s.prefix+key).Err()
}

func (s *RefreshStore) set(ctx context.Context, key string, session baseStore.RefreshSession, ttl time.Duration) error {
	payload, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.prefix+key, payload, ttl).Err()
}
