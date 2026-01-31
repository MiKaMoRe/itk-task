package logger

import (
	"io"
	"log/slog"
	"os"
	"sync"

	"itk-task/internal/config"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	log  *slog.Logger
	once sync.Once
)

func MustInit(env string) {
	once.Do(func() {
		rotator := &lumberjack.Logger{
			Filename:   "logs/app.log",
			MaxSize:    32,
			MaxBackups: 10,
			MaxAge:     28,
			Compress:   true,
		}

		var handler slog.Handler

		multiWriter := io.MultiWriter(os.Stdout, rotator)

		switch env {
		case config.EnvDev:
			handler = slog.NewTextHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelDebug})
		case config.EnvTest:
			handler = slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})
		case config.EnvProd:
			handler = slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{Level: slog.LevelInfo})
		default:
			panic("Logger: invalid environment")
		}

		log = slog.New(handler)

		slog.SetDefault(log)

		log.Info("Logger initialized", "ENV", env)
	})
}

func Debug(msg string, args ...any) {
	log.Debug(msg, args...)
}

func Info(msg string, args ...any) {
	log.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	log.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	log.Error(msg, args...)
}
