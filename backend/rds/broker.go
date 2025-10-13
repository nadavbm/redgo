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
}

type Broker interface {
	AppendToStream()
}

func NewBroker() *broker {
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password set
		DB:       0,  // Use default DB
		Protocol: 2,  // Connection protocol
	})
	b := &broker{
		ctx:           context.TODO(),
		logger:        logger.New(),
		client:        client,
		requestsGroup: "requests:shoes",
	}
	return b
}

func (b *broker) ReadFromStream() {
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
				fmt.Printf("ID: %s, Values: %v\n", msg.ID, msg.Values)
			}
		}
	}
}
