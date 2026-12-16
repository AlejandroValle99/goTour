package main

import (
	"context"
	"goTour/api"
	"goTour/api/service"
	"log"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}


func run() error {
	var ctx = context.Background()

	rdb, err := service.NewRedisClient(ctx, "localhost:6379")

	if err != nil {
		return err
	}

	defer rdb.Close()

	userService := service.NewUserService(rdb)


	return api.New(userService)
}












