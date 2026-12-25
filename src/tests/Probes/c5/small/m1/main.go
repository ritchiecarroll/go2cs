package main

import (
	"fmt"
	"sync"
)

type client interface{ Get(name string) int }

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

func main() {
	m := &clientMock{GetFunc: func(s string) int { return len(s) }}
	var c client = m
	fmt.Println(c.Get("abc"), len(m.GetCalls()), m.GetCalls()[0].Name)
}
