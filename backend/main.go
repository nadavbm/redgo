package main

import (
	"time"

	"github.com/nadavbm/redgo/backend/logger"
	"github.com/nadavbm/redgo/backend/rds"
)

func main() {
	logger := logger.New()
	broker := rds.NewBroker()
	for {
		logger.Info("Read from stream with xread")
		broker.ReadFromStream()
		time.Sleep(300 * time.Millisecond)
	}
}
