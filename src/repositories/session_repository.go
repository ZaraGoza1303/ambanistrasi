package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionRepository interface {
	SaveRefreshToken(ctx context.Context, jti string, tokenHash string, ttl time.Duration) error
	GetRefreshToken(ctx context.Context, jti string) (string, error)
	IsRefreshTokenExists(ctx context.Context, jti string) (bool, error)
	DeleteRefreshToken(ctx context.Context, jti string) error
	BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

type sessionRepository struct {
	rdb *redis.Client
}

func NewSessionRepository(rdb *redis.Client) SessionRepository {
	return &sessionRepository{rdb: rdb}
}

func (r *sessionRepository) SaveRefreshToken(ctx context.Context, jti string, tokenHash string, ttl time.Duration) error {
	key := fmt.Sprintf("refresh:%s", jti)

	if err := r.rdb.SetEx(ctx, key, tokenHash, ttl).Err(); err != nil {
		return err
	}

	return nil
}

func (r *sessionRepository) GetRefreshToken(ctx context.Context, jti string) (string, error) {
	key := fmt.Sprintf("refresh:%s", jti)

	value, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		return "", nil
	}

	return value, nil
}

func (r *sessionRepository) IsRefreshTokenExists(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("refresh:%s", jti)

	count, err := r.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *sessionRepository) DeleteRefreshToken(ctx context.Context, jti string) error {
	key := fmt.Sprintf("refresh:%s", jti)

	if err := r.rdb.Del(ctx, key).Err(); err != nil {
		return err
	}

	return nil
}

func (r *sessionRepository) BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}

	key := fmt.Sprintf("blacklist:%s", jti)
	if err := r.rdb.SetEx(ctx, key, "1", ttl).Err(); err != nil {
		return err
	}

	return nil
}

func (r *sessionRepository) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("blacklist:%s", jti)

	count, err := r.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
