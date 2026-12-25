package main

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"testing"
)

type stub struct {
	testing.TB
	logs []string
}

func (s *stub) Helper()                   {}
func (s *stub) Name() string              { return "stub" }
func (s *stub) Cleanup(f func())          { s.logs = append(s.logs, "cleanup") }
func (s *stub) Log(a ...any)              { s.logs = append(s.logs, fmt.Sprint(a...)) }
func (s *stub) Logf(f string, a ...any)   { s.logs = append(s.logs, fmt.Sprintf(f, a...)) }
func (s *stub) Error(a ...any)            { s.logs = append(s.logs, "E "+fmt.Sprint(a...)) }
func (s *stub) Errorf(f string, a ...any) { s.logs = append(s.logs, "E "+fmt.Sprintf(f, a...)) }
func (s *stub) Fatal(a ...any)            { s.logs = append(s.logs, "F "+fmt.Sprint(a...)); panic(s) }
func (s *stub) Fatalf(f string, a ...any) {
	s.logs = append(s.logs, "F "+fmt.Sprintf(f, a...))
	panic(s)
}
func (s *stub) FailNow()     { s.logs = append(s.logs, "failnow"); panic(s) }
func (s *stub) Fail()        { s.logs = append(s.logs, "fail") }
func (s *stub) Failed() bool { return len(s.logs) > 0 }

func run(name string, f func(s *stub)) {
	s := &stub{}
	defer func() {
		r := recover()
		fmt.Println(name, len(s.logs), r != nil, r == any(s))
		for _, l := range s.logs {
			fmt.Printf("  %.300q\n", l)
		}
	}()
	f(s)
}

type svc struct{ mock.Mock }

func (m *svc) Get(k string) (int, error) { a := m.Called(k); return a.Int(0), a.Error(1) }

type su struct {
	suite.Suite
	n int
}

func (s *su) TestA() { s.n++; s.Equal(1, s.n) }

var _ require.TestingT = (*stub)(nil)

func main() {
	run("assert", func(s *stub) {
		assert.True(s, true)
		fmt.Println(assert.ErrorContains(s, nil, "x"), assert.Len(s, []int{1}, 1), assert.Empty(s, ""))
	})
	run("require", func(s *stub) { require.NoError(s, nil); require.Nil(s, nil); require.FailNow(s, "stop") })
	run("mock", func(s *stub) {
		m := &svc{}
		m.Test(s)
		m.On("Get", "a").Return(3, nil).Once()
		fmt.Println(m.Get("a"))
		m.AssertExpectations(s)
		m.AssertNumberOfCalls(s, "Get", 2)
	})
	x := &su{}
	_, ok := any(x).(suite.TestingSuite)
	fmt.Println(ok)
}
