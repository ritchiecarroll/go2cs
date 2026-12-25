package main

import (
	"fmt"
	"sync"
)

type mux struct{ wg sync.WaitGroup }

func (m *mux) SendRequest(name string, wantReply bool, payload []byte) (bool, []byte, error) {
	defer m.wg.Done()
	fmt.Println(name, wantReply, payload == nil, len(payload))
	return true, nil, nil
}

func takeMap(m map[string]int, p *int, e error) {
	defer done.Done()
	fmt.Println(m == nil, p == nil, e == nil)
}

var done sync.WaitGroup

func main() {
	a := &mux{}
	a.wg.Add(1)
	go a.SendRequest("hello", false, nil)
	a.wg.Wait()
	done.Add(1)
	go takeMap(nil, nil, nil)
	done.Wait()
}
