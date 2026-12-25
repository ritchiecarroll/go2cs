package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"

	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/klog/v2"
	"k8s.io/klog/v2/textlogger"
)

type hf = func(logger klog.Logger, err error, msg string, keysAndValues ...interface{})

func one(kind string, h hf, err error, msg string, kv ...interface{}) string {
	var buffer bytes.Buffer
	logger := textlogger.NewLogger(textlogger.NewConfig(textlogger.FixedTime(time.Date(2009, 12, 1, 13, 30, 40, 42000, time.UTC)), textlogger.Output(&buffer)))
	_, _, line, _ := runtime.Caller(0)
	h(logger, err, msg, kv...)
	s := buffer.String()
	i := strings.Index(s, "main.go:")
	want := fmt.Sprintf("main.go:%d]", line+1)
	if i < 0 || !strings.HasPrefix(s[i:], want) {
		return kind + " WRONG " + s[strings.Index(s, "] ")-14:strings.Index(s, "] ")]
	}
	return kind + " ok"
}

func main() {
	hs := []struct {
		n string
		f hf
	}{
		{"WithLogger", func(logger klog.Logger, err error, msg string, keysAndValues ...interface{}) {
			helper, logger := logger.WithCallStackHelper()
			helper()
			utilruntime.HandleErrorWithLogger(logger, err, msg, keysAndValues...)
		}},
		{"WithContext", func(logger klog.Logger, err error, msg string, keysAndValues ...interface{}) {
			helper, logger := logger.WithCallStackHelper()
			helper()
			utilruntime.HandleErrorWithContext(klog.NewContext(context.Background(), logger), err, msg, keysAndValues...)
		}},
	}
	for _, h := range hs {
		m := map[string]int{}
		for i := range 300 {
			if i == 0 {
				fmt.Println("first", one(h.n, h.f, nil, "hello world"))
			}
			m[one(h.n, h.f, errors.New("fake"), "ignore", "a", 1)]++
		}
		fmt.Println(m)
	}
}
