package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/cenkalti/backoff/v5"
	"github.com/go-resty/resty/v2"
	"github.com/panjf2000/ants/v2"
	"github.com/sony/gobreaker/v2"
)

type user struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}
type apiErr struct {
	Code int `json:"code"`
}

func main() {
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/user/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.PathValue("id") == "0" {
			w.WriteHeader(404)
			fmt.Fprint(w, `{"code":7}`)
			return
		}
		fmt.Fprintf(w, `{"name":%q,"age":%d}`, r.PathValue("id")+r.URL.Query().Get("q")+r.Header.Get("X-A"), len(r.Header.Get("Authorization")))
	})
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%s %s %s", r.Method, r.Header.Get("Content-Type"), b)
	})
	mux.HandleFunc("/form", func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(1 << 20)
		keys := []string{}
		for k, v := range r.MultipartForm.File {
			f, _ := v[0].Open()
			b, _ := io.ReadAll(f)
			keys = append(keys, k+"="+v[0].Filename+":"+string(b))
		}
		sort.Strings(keys)
		fmt.Fprint(w, keys, r.FormValue("a"))
	})
	mux.HandleFunc("/flaky", func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) < 3 {
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, "ok after ", hits.Load())
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) { time.Sleep(300 * time.Millisecond) })
	mux.HandleFunc("/redir", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/echo", 302) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := resty.New().SetBaseURL(srv.URL).SetHeader("X-A", "!").SetRetryCount(3).SetRetryWaitTime(time.Millisecond).AddRetryCondition(func(r *resty.Response, err error) bool { return r.StatusCode() == 503 })
	c.OnBeforeRequest(func(_ *resty.Client, r *resty.Request) error { r.SetQueryParam("q", "Q"); return nil })
	var u user
	var e apiErr
	r, err := c.R().SetPathParam("id", "a b").SetAuthToken("tok").SetResult(&u).Get("/user/{id}")
	fmt.Println(r.StatusCode(), err, u, r.Header().Get("Content-Type"), r.IsSuccess())
	r, err = c.R().SetPathParam("id", "0").SetResult(&user{}).SetError(&e).Get("/user/{id}")
	fmt.Println(r.Status(), err, e, r.IsError(), r.Error().(*apiErr).Code)
	r, err = c.R().SetBody(user{"bob", 3}).Post("/echo")
	fmt.Println(r, err)
	r, err = c.R().SetBody(map[string]any{"b": 1, "a": []int{1}}).Put("/echo")
	fmt.Println(r, err)
	r, err = c.R().SetFormData(map[string]string{"k": "v w", "a": "é"}).Post("/echo")
	fmt.Println(r, err)
	r, err = c.R().SetFileReader("f", "x.txt", strings.NewReader("content")).SetFormData(map[string]string{"a": "z"}).Post("/form")
	fmt.Println(r, err)
	r, err = c.R().Get("/flaky")
	fmt.Println(r, err, r.Request.Attempt)
	r, err = c.R().Get("/redir")
	fmt.Println(r, err)
	_, err = resty.New().SetTimeout(50 * time.Millisecond).R().Get(srv.URL + "/slow")
	var ne interface{ Timeout() bool }
	fmt.Println(errors.As(err, &ne) && ne.Timeout())

	cb := gobreaker.NewCircuitBreaker[int](gobreaker.Settings{Name: "cb", Timeout: 50 * time.Millisecond, ReadyToTrip: func(c gobreaker.Counts) bool { return c.ConsecutiveFailures > 2 }, OnStateChange: func(n string, f, t gobreaker.State) { fmt.Println(n, f, "->", t) }})
	for range 5 {
		_, err := cb.Execute(func() (int, error) { return 0, errors.New("bad") })
		fmt.Print(err, "; ")
	}
	time.Sleep(80 * time.Millisecond)
	n, err := cb.Execute(func() (int, error) { return 5, nil })
	fmt.Println(n, err, cb.State(), cb.Counts().TotalSuccesses)

	vs := []*semver.Version{}
	for _, s := range []string{"1.2.3", "v1.0", "1.3.0-beta.2", "1.3.0", "0.4.2", "1.3.0-beta.10", "2"} {
		v, err := semver.NewVersion(s)
		if err != nil {
			panic(err)
		}
		vs = append(vs, v)
	}
	sort.Sort(semver.Collection(vs))
	fmt.Println(vs)
	for _, s := range []string{">= 1.2, < 2", "^1.2.3", "~1.3.0-0", "1.x || 0.4.2", "!=1.0.0"} {
		k, err := semver.NewConstraint(s)
		for _, v := range vs {
			fmt.Print(k.Check(v), " ")
		}
		fmt.Println(k, err)
	}
	k, _ := semver.NewConstraint(">2")
	ok, why := k.Validate(vs[0])
	fmt.Println(ok, why, vs[3].IncMinor(), vs[0].Compare(vs[1]))
	_, err = semver.NewVersion("1.2.x")
	fmt.Println(err)
	j, _ := json.Marshal(vs[2])
	fmt.Println(string(j))

	tries := 0
	res, err := backoff.Retry(context.Background(), func() (string, error) {
		if tries++; tries < 4 {
			return "", errors.New("again")
		}
		return "done", nil
	}, backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)), backoff.WithNotify(func(err error, d time.Duration) { fmt.Print(err, d, " ") }))
	fmt.Println(res, err, tries)
	_, err = backoff.Retry(context.Background(), func() (int, error) { return 0, backoff.Permanent(errors.New("stop")) })
	fmt.Println(err)

	var sum atomic.Int64
	var wg sync.WaitGroup
	p, _ := ants.NewPoolWithFunc(10, func(i any) { sum.Add(int64(i.(int))); wg.Done() })
	defer func() { p.Release() }()
	for i := range 1000 {
		wg.Add(1)
		p.Invoke(i)
	}
	wg.Wait()
	caught := make(chan any, 1)
	q, _ := ants.NewPool(2, ants.WithPanicHandler(func(v any) { caught <- v }), ants.WithNonblocking(true))
	q.Submit(func() { panic("in pool") })
	fmt.Println(sum.Load(), p.Cap(), <-caught)
	block := make(chan int)
	q.Submit(func() { <-block })
	q.Submit(func() { <-block })
	time.Sleep(20 * time.Millisecond)
	fmt.Println(q.Submit(func() {}), q.Running())
	close(block)
}
