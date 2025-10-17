package rds

import (
	"context"
	"fmt"
	"log"

	"github.com/nadavbm/redgo/backend/logger"
	"github.com/redis/go-redis/v9"
)

type broker struct {
	ctx           context.Context
	logger        *logger.Log
	client        *redis.Client
	requestsGroup string
	responseGroup string
}

type Broker interface {
	AddToStream(data map[string]interface{}) error
	ReadFromStream()
}

func NewBroker() *broker {
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
		DB:       0,            // Use default DB
		Protocol: 2,            // Connection protocol
	})
	b := &broker{
		ctx:           context.TODO(),
		logger:        logger.New(),
		client:        client,
		requestsGroup: "requests:shoes",
		responseGroup: "responses:shoes",
	}
	return b
}

func (b *broker) AddToStream(data map[string]interface{}) error {
	args := &redis.XAddArgs{
		Stream: b.responseGroup,
		MaxLen: 1000,
		Approx: true,
		Values: data,
	}
	id, err := b.client.XAdd(b.ctx, args).Result()
	if err != nil {
		err = fmt.Errorf("XAdd failed: %v", err)
		return err
	}

	b.logger.Info(fmt.Sprintf("Written to stream with ID: %s and product id %s", id, data["uuid"]))
	return nil
}

func (b *broker) ReadFromStream() map[string]interface{} {
	ctx := context.TODO()
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
	})

	for {
		streams, err := client.XRead(ctx, &redis.XReadArgs{
			Streams: []string{b.requestsGroup, "$"},
			Block:   0,
			Count:   1,
		}).Result()
		if err != nil {
			log.Fatalf("XRead failed: %v", err)
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				id := msg.Values["uuid"]
				b.logger.Info(fmt.Sprintf("read from stream message with id %s and uuid %s, message %v", msg.ID, id.(string), msg.Values))
				return msg.Values
			}
		}
	}
}
