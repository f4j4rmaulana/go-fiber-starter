package logger

import (
	"log"

	"go.uber.org/zap"
)

var Log *zap.Logger

// Init initialises the zap logger.
func Init() {
	var err error
	Log, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("[logger] failed to initialise: %v", err)
	}
	log.Println("[logger] zap logger initialised")
}
