// The sample program for go.uber.org/zap v1.28.0: JSON lines without a clock, a level that filters, and a sugared logger.
package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	level := zap.NewAtomicLevelAt(zap.InfoLevel)
	enc := zapcore.EncoderConfig{MessageKey: "msg", LevelKey: "level", NameKey: "logger", CallerKey: "caller",
		EncodeLevel: zapcore.LowercaseLevelEncoder, EncodeDuration: zapcore.StringDurationEncoder, EncodeCaller: zapcore.ShortCallerEncoder}
	log := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(enc), zapcore.AddSync(os.Stdout), level))
	log.Debug("not written")
	log.Info("served", zap.String("path", "/a \"b\""), zap.Int("status", 200), zap.Duration("took", 1500*time.Microsecond), zap.Strings("tags", []string{"x", "y"}))
	child := log.Named("db").With(zap.Namespace("query"), zap.Int("rows", 3))
	child.Warn("slow", zap.Error(errors.New("timeout")))
	level.SetLevel(zap.DebugLevel)
	log.Sugar().Debugw("now written", "n", 1, "ok", true)
	log.Sugar().Errorf("%d of %d", 1, 2)
	fmt.Println(level.Level())
}
