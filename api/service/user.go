package service

import (
	"context"
	"encoding/json"
	"goTour/api/types"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// UserService is the business-logic layer for users. It knows nothing about
// HTTP; handlers call it and translate its errors into status codes.
type UserService interface {
	GetUser(ctx context.Context, email string) (*types.User, error)
	CreateUser(ctx context.Context, user types.User) error
}

// userService is an in-memory implementation. Swap it for a Redis-backed one
// later; as long as it satisfies UserService, the handlers don't change.
type userService struct {
	RedisClient *redis.Client
}

func NewUserService(rdb *redis.Client) UserService {
	return &userService{
		RedisClient: rdb,
	}
}

func (s *userService) GetUser(ctx context.Context, email string) (*types.User, error) {
	if email == "" {
		return nil, ErrEmailRequired
	}
// TODO CHANGE FOR REDIS LOOKUP
	data, err := s.RedisClient.Get(ctx,email).Result()

	if err == redis.Nil {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	var user types.User

	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, err
	}
	
	return &user, nil
}


func (s *userService) CreateUser(ctx context.Context, user types.User) error {

	userId := uuid.New()
	user.UserId = &userId

	userToWrite, err := json.Marshal(user)

	if err != nil {
		return err
	}

	errRedis := s.RedisClient.Set(ctx, userId.String(), userToWrite, 0).Err()

	if errRedis != nil {
        return errRedis
    }

	return nil
	
}
