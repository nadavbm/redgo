package rds

import (
	"context"
	"fmt"

	"github.com/nadavbm/redgo/backend/logger"
	"github.com/redis/go-redis/v9"
)

// broker uses client to connect read and other commands \ operations in redis
type broker struct {
	ctx       context.Context
	logger    *logger.Log
	client    *redis.Client
	reqStream string
	resStream string
}

// Broker performs actions in redis
type Broker interface {
	AddToStream(data map[string]interface{}) error
	ReadFromStream()
}

// NewBroker creates an instance of broker
func NewBroker() *broker {
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
		DB:       0,            // Use default DB
		Protocol: 2,            // Connection protocol
	})
	b := &broker{
		ctx:       context.TODO(),
		logger:    logger.New(),
		client:    client,
		reqStream: "requests:shoes",
		resStream: "responses:shoes",
	}
	return b
}

// AddToStream takes data and add a message to response stream
func (b *broker) AddToStream(data map[string]interface{}) error {
	args := &redis.XAddArgs{
		Stream: b.resStream,
		MaxLen: 1000,
		Approx: true,
		Values: data,
	}
	id, err := b.client.XAdd(b.ctx, args).Result()
	if err != nil {
		err = fmt.Errorf("broker.AddToStream: %v", err)
		return err
	}

	b.logger.Info(fmt.Sprintf("Written to stream with ID: %s and product id %s", id, data["uuid"]))
	return nil
}

// ReadFromStream wait for new messages in stream
func (b *broker) ReadFromStream() map[string]interface{} {
	ctx := context.TODO()
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
	})

	for {
		streams, err := client.XRead(ctx, &redis.XReadArgs{
			Streams: []string{b.reqStream, "$"},
			Block:   0,
			Count:   1,
		}).Result()
		if err != nil {
			b.logger.Error("broker.XRead: failed to read from stream "+b.reqStream, err)
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				id := msg.Values["uuid"]
				b.logger.Info(fmt.Sprintf("read from stream message with id %s and uuid %s, product name %v", msg.ID, id.(string), msg.Values["name"]))
				return msg.Values
			}
		}
	}
}
