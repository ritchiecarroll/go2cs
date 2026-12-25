package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/sirupsen/logrus"
)

func helper(l *logrus.Logger) { l.Info("helper") }

func main() {
	l := logrus.New()
	l.SetOutput(os.Stdout)
	l.SetReportCaller(true)
	l.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true, CallerPrettyfier: func(f *runtime.Frame) (string, string) {
		return f.Function, fmt.Sprintf("%s:%d", filepath.Base(f.File), f.Line)
	}})
	l.Info("a")
	l.WithField("k", 1).Infof("b %d", 1)
	helper(l)
	func() { l.Warnln("c") }()
	logrus.SetReportCaller(true)
	logrus.SetOutput(os.Stdout)
	logrus.SetFormatter(l.Formatter)
	logrus.Info("std")
}
