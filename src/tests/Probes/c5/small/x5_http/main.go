package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(20 * time.Millisecond)
		fmt.Fprint(w, "hi ", r.URL.Query().Get("n"))
	}))
	defer srv.Close()
	res := make([]string, 200)
	var wg sync.WaitGroup
	for i := range res {
		wg.Go(func() {
			r, err := http.Get(fmt.Sprintf("%s/?n=%d", srv.URL, i))
			if err != nil {
				res[i] = err.Error()
				return
			}
			b, _ := io.ReadAll(r.Body)
			r.Body.Close()
			res[i] = string(b)
		})
	}
	wg.Wait()
	bad := 0
	for i, s := range res {
		if s != fmt.Sprint("hi ", i) {
			bad++
		}
	}
	fmt.Println("bad", bad)
}
