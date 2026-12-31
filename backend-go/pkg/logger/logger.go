package logger

import (
	"backend-go/config"

	"github.com/gofiber/fiber/v3/log"
)

var levelStr = []string{
	"trace",
	"debug",
	"info",
	"warn",
	"error",
	"fatal",
	"panic",
}

var currentLevel = log.LevelInfo

func InitLogger(cfg *config.LogConfig) {
	currentLevel = log.Level(0)
	for i, v := range levelStr {
		if v == cfg.Level {
			currentLevel = log.Level(i)
			break
		}
	}
	log.SetLevel(currentLevel)
}

func IsDebugEnabled() bool {
	return currentLevel <= log.LevelDebug
}
