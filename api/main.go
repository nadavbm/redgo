package main

import (
	"github.com/nadavbm/redgo/api/logger"
	"github.com/nadavbm/redgo/api/server"
)

func main() {
	logger := logger.New()
	server := server.New(logger, ":8080")
	if err := server.Run(); err != nil {
		panic(err)
	}
}
