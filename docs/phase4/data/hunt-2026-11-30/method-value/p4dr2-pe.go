package main

import (
	"fmt"
	"sync"
)

type shard struct {
	sync.Mutex
	n int
}

type table struct {
	shards [4]shard
}

func (t table) total() int {
	sum := 0
	for i := range t.shards {
		t.shards[i].Lock()
		sum += t.shards[i].n
		t.shards[i].Unlock()
	}
	return sum
}

func main() {
	var shards [4]shard
	for i := range shards {
		shards[i].Lock()
		shards[i].n += i
		shards[i].Unlock()
	}
	var t table
	t.shards[2].Lock()
	t.shards[2].n = 5
	t.shards[2].Unlock()
	fmt.Println(shards[3].n, t.shards[2].n)
}
