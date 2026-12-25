package cs

import "sync"

type client interface{ Get(name string) int }

var _ client = &clientMock{}

type clientMock struct {
	GetFunc func(name string) int
	calls   struct {
		Get []struct {
			Name string
		}
	}
	lockGet sync.RWMutex
}

func (mock *clientMock) Get(name string) int {
	callInfo := struct {
		Name string
	}{Name: name}
	mock.lockGet.Lock()
	mock.calls.Get = append(mock.calls.Get, callInfo)
	mock.lockGet.Unlock()
	return mock.GetFunc(name)
}

func (mock *clientMock) GetCalls() []struct {
	Name string
} {
	var calls []struct {
		Name string
	}
	mock.lockGet.RLock()
	calls = mock.calls.Get
	mock.lockGet.RUnlock()
	return calls
}


type App struct{ c client }

func NewApp(c client) *App { return &App{c} }

func (a *App) Run() int { return a.c.Get("abc") }

func Demo() (int, int) {
	m := &clientMock{GetFunc: func(s string) int { return len(s) }}
	n := NewApp(m).Run()
	return n, len(m.GetCalls())
}
