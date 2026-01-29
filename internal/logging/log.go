package logging

import (
	"internal-image-generator/internal/config"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"gopkg.in/natefinch/lumberjack.v2"
)

var ApplicationLogger *zap.SugaredLogger

func NewLogger() (*zap.SugaredLogger, error) {
	logLevel := config.GetLoggingLevel()
	var level zapcore.Level
	err := level.Set(logLevel)
	if err != nil {
		return nil, err
	}

	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339)

	fileWriter := &lumberjack.Logger{
		Filename:   config.GetLoggingFileName(),
		MaxSize:    config.GetLoggingMaxSize(),
		MaxBackups: config.GetLoggingMaxBackups(),
		MaxAge:     config.GetLoggingMaxAge(),
		Compress:   true, //gzip compression
	}

	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(fileWriter),
		level,
	)

	stdoutCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		level,
	)

	core := zapcore.NewTee(fileCore, stdoutCore)
	logger := zap.New(core, zap.AddCaller()).With(
		zap.String("service", config.GetAppName()))
	ApplicationLogger = logger.Sugar()
	return ApplicationLogger, nil
}
