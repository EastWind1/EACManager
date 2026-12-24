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

func getLevel(str string) log.Level {
	for i, v := range levelStr {
		if v == str {
			return log.Level(i)
		}
	}
	return log.Level(0)
}

func InitLogger(cfg *config.LogConfig) {
	currentLevel = getLevel(cfg.Level)
	log.SetLevel(currentLevel)
}

func IsDebugEnabled() bool {
	return currentLevel <= log.LevelDebug
}
