package service

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)


func NewRedisClient(ctx context.Context, addr string) (*redis.Client, error){
	rdb := redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "", // no password set
        DB:       0,  // use default DB
    })
	
	if err := rdb.Ping(ctx).Err(); err != nil {
		rdb.Close()
		return nil, fmt.Errorf("Connect to redis at %s: %w", addr, err)

	}
	return rdb, nil

}