package redis

import (
	"cinema-booking/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var redisSeatsKey = "show:%d:seats"

type SeatCache struct {
	rd *redis.Client
}

func NewSeatCache(rd *redis.Client) *SeatCache {
	return &SeatCache{rd: rd}
}

func (c *SeatCache) GetByShowID(ctx context.Context, movieID int64) ([]domain.SeatAvailability, error) {
	key := fmt.Sprintf("show:%d:seats", movieID)
	data, err := c.rd.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var seats []domain.SeatAvailability
	if err = json.Unmarshal(data, &seats); err != nil {
		return nil, err
	}

	return seats, nil
}

func (c *SeatCache) SetSeats(ctx context.Context, showID int64, seats []domain.SeatAvailability) error {
	key := fmt.Sprintf("show:%d:seats", showID)
	data, err := json.Marshal(seats)
	if err != nil {
		return err
	}

	cmd := c.rd.Set(ctx, key, data, 10*time.Minute)
	if cmd.Err() != nil {
		return cmd.Err()
	}
	return nil
}

func (c *SeatCache) DeleteSeats(ctx context.Context, showID int64) error {
	key := fmt.Sprintf(redisSeatsKey, showID)
	return c.rd.Del(ctx, key).Err()
}
