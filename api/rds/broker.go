package rds

import (
	"context"
	"fmt"
	"time"

	"github.com/nadavbm/redgo/api/logger"
	"github.com/redis/go-redis/v9"
)

// Broker connecting to redis to send and receive data from streams
type Broker struct {
	ctx       context.Context
	logger    *logger.Log
	client    *redis.Client
	reqStream string
	resStream string
}

// NewBroker creates a new instance of redis broker
func NewBroker() *Broker {
	client := redis.NewClient(&redis.Options{
		Addr:     "redis:6379",
		Password: "mypassword", // No password set
	})
	b := &Broker{
		ctx:       context.TODO(),
		logger:    logger.New(),
		client:    client,
		reqStream: "requests:shoes",
		resStream: "responses:shoes",
	}
	return b
}

func (b *Broker) InitBroker() {
	b.client.FlushAll(b.ctx)
}

// AddToStream takes a message and add it to requests stream
func (b *Broker) AddToStream(data map[string]interface{}) error {
	args := &redis.XAddArgs{
		Stream: b.reqStream,
		MaxLen: 1000,
		Approx: true,
		Values: data,
	}
	id, err := b.client.XAdd(b.ctx, args).Result()
	if err != nil {
		err = fmt.Errorf("broker.AddToStream: %v", err)
		return err
	}

	b.logger.Info("add to stream message with id " + id)
	return nil
}

// ReadFromStream and returns data if uuid is equal to the given uuid (from http handler)
func (b *Broker) ReadFromStream(uUid string) (map[string]interface{}, error) {
	for {
		streams, err := b.client.XRead(b.ctx, &redis.XReadArgs{
			Streams: []string{b.resStream, "$"},
			Count:   1,
			Block:   time.Duration(10 * time.Millisecond),
		}).Result()
		if err != nil {
			b.logger.Error("failed to read from stream", err)
			return nil, err
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				if checkProductUuid(uUid, msg.Values) {
					id := msg.Values["uuid"]
					b.logger.Info(fmt.Sprintf("read from stream message with id %s and uuid %s, message %v", msg.ID, id.(string), msg.Values))
					return msg.Values, nil
				}
			}
		}
	}
}

// checkProductUuid verify that the message match the given uuid
func checkProductUuid(uuid string, message map[string]interface{}) bool {
	return uuid == message["uuid"]
}
