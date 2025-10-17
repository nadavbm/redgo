package main

import (
	"github.com/nadavbm/redgo/backend/logger"
	"github.com/nadavbm/redgo/backend/rds"
)

func main() {
	logger := logger.New()
	broker := rds.NewBroker()
	for {
		data := broker.ReadFromStream()
		if err := broker.AddToStream(data); err != nil {
			logger.Error("failed to add to stream", err)
		}
	}
}
