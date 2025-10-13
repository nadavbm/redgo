package rds

import (
	"context"
	"fmt"

	"github.com/nadavbm/redgo/api/logger"
	"github.com/redis/go-redis/v9"
)

type Broker struct {
	ctx           context.Context
	logger        *logger.Log
	client        *redis.Client
	requestsGroup string
}

func NewBroker() *Broker {
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
	})
	b := &Broker{
		ctx:           context.TODO(),
		logger:        logger.New(),
		client:        client,
		requestsGroup: "requests:shoes",
	}
	return b
}

func (b *Broker) AddToStream(data map[string]interface{}) error {
	args := &redis.XAddArgs{
		Stream: b.requestsGroup,
		MaxLen: 1000,
		Approx: true,
		Values: data,
	}
	id, err := b.client.XAdd(b.ctx, args).Result()
	if err != nil {
		err = fmt.Errorf("XAdd failed: %v", err)
		return err
	}

	b.logger.Info("Written to stream with ID: " + id)
	return nil
}
