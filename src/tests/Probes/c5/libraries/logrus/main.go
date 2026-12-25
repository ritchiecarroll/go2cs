package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	log "github.com/sirupsen/logrus"
)

type hook struct{ n int }

func (h *hook) Levels() []log.Level { return []log.Level{log.WarnLevel, log.ErrorLevel} }
func (h *hook) Fire(e *log.Entry) error {
	h.n++
	fmt.Println("hook:", e.Level, e.Message, len(e.Data))
	return nil
}

func main() {
	at := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	log.SetOutput(os.Stdout)
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.DebugLevel)
	log.WithTime(at).WithFields(log.Fields{"animal": "walrus", "size": 10}).Info("A group of walrus emerges from the ocean")
	log.WithTime(at).WithFields(log.Fields{"omg": true, "number": 122, "err": errors.New("x")}).Warn("The group's number increased tremendously!")
	contextLogger := log.WithTime(at).WithFields(log.Fields{"common": "this is a common field", "msg": "clash"})
	contextLogger.Info("I'll be logged with common and other field")
	contextLogger.WithError(errors.New("bad")).Error("Me too")
	l := log.New()
	l.Out = os.Stdout
	l.Formatter = &log.TextFormatter{DisableColors: true, FullTimestamp: true}
	h := &hook{}
	l.AddHook(h)
	l.WithTime(at).WithFields(log.Fields{"b": 1, "a": "two words", "c": []int{1}, "d": 1.5, "e": nil}).Info("text")
	l.WithTime(at).Warnf("warn %d", 7)
	l.WithTime(at).Debug("not shown")
	l.Formatter = &log.TextFormatter{ForceColors: true, FullTimestamp: true, TimestampFormat: time.Kitchen}
	l.WithTime(at).WithField("k", "v").Error("colored")
	l.Formatter = &log.TextFormatter{DisableTimestamp: true, QuoteEmptyFields: true, FieldMap: log.FieldMap{log.FieldKeyLevel: "@level"}}
	l.WithField("empty", "").Info("map")
	func() {
		defer func() { e := recover().(*log.Entry); fmt.Println("panic:", e.Message, e.Level) }()
		l.WithField("p", 1).Panic("oh no")
	}()
	l.ExitFunc = func(code int) { fmt.Println("exit", code) }
	log.RegisterExitHandler(func() { fmt.Println("handler") })
	l.Fatal("fatal")
	lvl, err := log.ParseLevel("warning")
	fmt.Println(lvl, err, h.n)
	_, err = log.ParseLevel("loud")
	fmt.Println(err, log.AllLevels)
	var buf bytes.Buffer
	w := l.WriterLevel(log.InfoLevel)
	l.SetOutput(&buf)
	io.WriteString(w, "from a writer\n")
	w.Close()
	for i := 0; i < 100 && buf.Len() == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	fmt.Print(buf.String())
	l.SetReportCaller(true)
	buf.Reset()
	l.SetFormatter(&log.JSONFormatter{DisableTimestamp: true, PrettyPrint: true, CallerPrettyfier: nil})
	l.WithField("nested", map[string]int{"z": 1, "a": 2}).Info("<html>")
	fmt.Println(bytes.Contains(buf.Bytes(), []byte(`"func": "main.main"`)))
}
