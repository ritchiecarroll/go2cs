package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"example/moqt/store"
)

func fill(s store.Store) error {
	ctx := context.Background()
	if err := s.Put(ctx, store.Item{ID: 1, Tags: []string{"a"}}, store.Item{ID: 2}); err != nil {
		return err
	}
	it, err := s.Get(ctx, 7)
	if err != nil {
		return err
	}
	fmt.Println(it.ID, s.Now().Year())
	s.Each(func(i store.Item) bool { fmt.Println("each", i); return true })
	n, err := s.Copy(os.Stdout, map[string]struct{ N int }{"k": {3}})
	fmt.Println(n, err, s.Raw(3, "x"))
	return s.Close()
}

func main() {
	m := &store.StoreMock{
		PutFunc: func(ctx context.Context, items ...store.Item) error { fmt.Println("put", len(items)); return nil },
		GetFunc: func(ctx context.Context, id int) (*store.Item, error) {
			if id < 0 {
				return nil, errors.New("neg")
			}
			return &store.Item{ID: id}, nil
		},
		EachFunc:  func(fn func(store.Item) bool) { fn(store.Item{ID: 9}) },
		NowFunc:   func() time.Time { return time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC) },
		CopyFunc:  func(w io.Writer, m map[string]struct{ N int }) (int64, error) { return int64(m["k"].N), nil },
		RawFunc:   func(n int, s string) [2]byte { return [2]byte{byte(n), s[0]} },
		CloseFunc: func() error { return errors.New("closed") },
	}
	fmt.Println(fill(m))
	fmt.Println(len(m.PutCalls()), m.PutCalls()[0].Items[0].Tags, m.GetCalls()[0].ID, len(m.CloseCalls()), len(m.ResetCalls()))
	fmt.Println(m.CopyCalls()[0].M["k"].N, m.RawCalls()[0].S, m.RawCalls())
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); m.Get(context.TODO(), i) }()
	}
	wg.Wait()
	fmt.Println(len(m.GetCalls()))
	c := &store.CacheMock[string, int]{
		LoadFunc: func(key string) (int, bool) { return len(key), true },
		SaveFunc: func(key string, v int) {},
	}
	var ci store.Cache[string, int] = c
	ci.Save("a", 4)
	fmt.Println(ci.Load("abc"))
	fmt.Println(c.SaveCalls(), c.LoadCalls()[0].Key)
	defer func() { fmt.Println(recover()) }()
	m.Reset()
}
