package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/sirupsen/logrus/hooks/test"
)

type count struct{ n int }

func (c *count) Levels() []logrus.Level     { return []logrus.Level{logrus.WarnLevel, logrus.ErrorLevel} }
func (c *count) Fire(e *logrus.Entry) error { c.n++; e.Data["hooked"] = c.n; return nil }

func main() {
	var b bytes.Buffer
	l := logrus.New()
	l.SetOutput(&b)
	l.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true, QuoteEmptyFields: true})
	c := &count{}
	l.AddHook(c)
	l.WithFields(logrus.Fields{"size": 10, "animal": "walrus", "none": ""}).Warn("a group")
	l.Debug("hidden")
	l.SetLevel(logrus.DebugLevel)
	l.Debugf("shown %d", 1)
	l.SetFormatter(&logrus.JSONFormatter{DisableTimestamp: true, FieldMap: logrus.FieldMap{logrus.FieldKeyMsg: "text"}})
	l.WithError(os.ErrNotExist).WithField("list", []int{1, 2}).Error("gone")
	l.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true, ForceColors: true})
	l.Info("in color")
	fmt.Printf("%q\n", b.String())
	fmt.Println(c.n, l.IsLevelEnabled(logrus.TraceLevel))
	level, err := logrus.ParseLevel("loud")
	fmt.Println(level, err)
	n, hook := test.NewNullLogger()
	n.WithField("k", "v").Info("kept")
	fmt.Println(len(hook.Entries), hook.LastEntry().Message, hook.LastEntry().Data)
	l.ExitFunc = func(code int) { fmt.Println("exit", code) }
	l.Fatal("end")
	func() {
		defer func() { fmt.Println(recover().(*logrus.Entry).Message) }()
		l.Panic("stop")
	}()
}
