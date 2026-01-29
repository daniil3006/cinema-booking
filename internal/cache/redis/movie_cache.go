package redis

import (
	"cinema-booking/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type MovieCache struct {
	rd *redis.Client
}

func NewMovieCache(rd *redis.Client) *MovieCache {
	return &MovieCache{rd: rd}
}

func (c *MovieCache) GetByID(ctx context.Context, movieID int64) (domain.Movie, error) {
	key := fmt.Sprintf("movie:%d", movieID)
	data, err := c.rd.Get(ctx, key).Bytes()
	if err != nil {
		return domain.Movie{}, err
	}
	var movie domain.Movie
	if err = json.Unmarshal(data, &movie); err != nil {
		return domain.Movie{}, err
	}

	return movie, nil
}

func (c *MovieCache) SetMovie(ctx context.Context, movie domain.Movie) error {
	key := fmt.Sprintf("movie:%d", movie.ID)
	data, err := json.Marshal(movie)
	if err != nil {
		return err
	}

	cmd := c.rd.Set(ctx, key, data, 10*time.Minute)
	if cmd.Err() != nil {
		return cmd.Err()
	}
	return nil
}
