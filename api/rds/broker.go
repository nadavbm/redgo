package rds

import (
	"context"
	"fmt"
	"time"

	"github.com/nadavbm/redgo/api/logger"
	"github.com/redis/go-redis/v9"
)

type Broker struct {
	ctx           context.Context
	logger        *logger.Log
	client        *redis.Client
	requestsGroup string
	responseGroup string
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
		responseGroup: "responses:shoes",
	}
	return b
}

func (b *Broker) InitBroker() {
	b.client.FlushAll(b.ctx)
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

	b.logger.Info("Add to stream message with id " + id)
	return nil
}

func (b *Broker) ReadFromStream(uUid string) (map[string]interface{}, error) {
	for {
		streams, err := b.client.XRead(b.ctx, &redis.XReadArgs{
			Streams: []string{b.responseGroup, "$"},
			Count:   1,
			Block:   time.Duration(20 * time.Millisecond),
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
		err = fmt.Errorf("no response with uuid %s", uUid)
		b.logger.Warn("empty response", err)
	}
}

func checkProductUuid(uuid string, message map[string]interface{}) bool {
	return uuid == message["uuid"]
}
