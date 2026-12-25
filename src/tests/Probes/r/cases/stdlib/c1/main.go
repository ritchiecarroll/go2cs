package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"
)

type bad struct{ N int }

func (bad) String() string { unsupported(); return "never" }

type badErr struct{}

func (badErr) Error() string { refusedInInitializer(); return "never" }

type badJSON struct{}

func (badJSON) MarshalJSON() ([]byte, error)  { unsupported(); return nil, nil }
func (*badJSON) UnmarshalJSON(b []byte) error { refusedInInitializer(); return nil }

type badGob struct{ X int }

func (badGob) GobEncode() ([]byte, error)  { unsupported(); return nil, nil }
func (*badGob) GobDecode(b []byte) error   { unsupported(); return nil }

type badText struct{}

func (badText) MarshalText() ([]byte, error) { unsupported(); return nil, nil }

type badWriter struct{}

func (badWriter) Write(p []byte) (int, error) { unsupported(); return 0, nil }

func try(name string, f func() any) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		s, isString := r.(string)
		var re runtime.Error
		err, isErr := r.(error)
		fmt.Println(name, "PANIC", isString, s, isErr, isErr && errors.As(err, &re))
	}()
	fmt.Println(name, f())
}

func main() {
	log.SetFlags(0)
	try("Sprint", func() any { return fmt.Sprint(bad{1}) })
	try("Sprintf", func() any { return fmt.Sprintf("%v %s %+v %d", bad{1}, badErr{}, []bad{{2}}, bad{3}) })
	var nilBad *bad
	try("nil pointer", func() any { return fmt.Sprint(nilBad) })
	try("Errorf", func() any { return fmt.Errorf("wrap: %w", badErr{}) })
	try("Fprint", func() any { _, err := fmt.Fprint(badWriter{}, "x"); return err })
	try("json.Marshal", func() any { b, err := json.Marshal(badJSON{}); return fmt.Sprint(string(b), err) })
	try("json.Unmarshal", func() any { return json.Unmarshal([]byte(`{"a":1}`), new(badJSON)) })
	try("json key", func() any { b, err := json.Marshal(map[badText]int{{}: 1}); return fmt.Sprint(string(b), err) })
	try("gob", func() any { return gob.NewEncoder(io.Discard).Encode(badGob{1}) })
	try("xml", func() any { b, err := xml.Marshal(badText{}); return fmt.Sprint(string(b), err) })
	fm := template.FuncMap{"bad": func() int { return unsupported() }, "init": func() int { return refusedInInitializer() }}
	for _, text := range []string{"a{{bad}}b", "a{{init}}b", "a{{.}}b", "a{{.String}}b"} {
		t := template.Must(template.New("t").Funcs(fm).Parse(text))
		try("template "+text, func() any { var b bytes.Buffer; err := t.Execute(&b, bad{1}); return fmt.Sprint(b.String(), " | ", err) })
	}
	t := template.Must(template.New("w").Parse("x"))
	try("template writer", func() any { return t.Execute(badWriter{}, nil) })
	try("sort", func() any { sort.Slice([]int{2, 1}, func(i, j int) bool { return unsupported() > 0 }); return nil })
	try("slices", func() any { slices.SortFunc([]int{2, 1}, func(a, b int) int { return unsupported() }); return nil })
	try("reflect call", func() any { return reflect.ValueOf(unsupported).Call(nil)[0].Int() })
	try("reflect method", func() any { return reflect.ValueOf(bad{}).MethodByName("String").Call(nil)[0].String() })
	once := sync.OnceValue(unsupported)
	try("OnceValue", func() any { return once() })
	try("OnceValue again", func() any { return once() })
	var o sync.Once
	try("Once", func() any { o.Do(func() { refusedInInitializer() }); return nil })
	try("Once again", func() any { o.Do(func() { unsupported() }); return "done" })
	var mu sync.Mutex
	try("mutex", func() any { mu.Lock(); defer mu.Unlock(); return unsupported() })
	try("mutex free", func() any { return mu.TryLock() })
	try("map write", func() any { m := map[any]int{}; m[unsupported()] = 1; return len(m) })
	try("range func", func() any {
		n := 0
		for x := range func(yield func(int) bool) { defer func() { n += 10 }(); yield(1); unsupported() } {
			n += x
		}
		return n
	})
	try("deferred twice", func() any {
		defer func() { r := recover(); fmt.Println("inner", r); panic(fmt.Sprint("again: ", r)) }()
		return refusedInInitializer()
	})

	var logged bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("/bad", func(w http.ResponseWriter, r *http.Request) { unsupported() })
	mux.HandleFunc("/init", func(w http.ResponseWriter, r *http.Request) { refusedInInitializer() })
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	s := httptest.NewUnstartedServer(mux)
	s.Config.ErrorLog = log.New(&logged, "", 0)
	s.Start()
	for _, p := range []string{"/bad", "/ok", "/init", "/init", "/ok"} {
		c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		resp, err := c.Get(s.URL + p)
		if err != nil {
			fmt.Println(p, "failed", errors.Is(err, io.EOF))
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		fmt.Println(p, resp.StatusCode, string(b))
	}
	s.Close()
	time.Sleep(100 * time.Millisecond)
	for _, l := range strings.Split(logged.String(), "\n") {
		if i := strings.Index(l, "http: panic serving"); i >= 0 {
			fmt.Println("log", l[strings.Index(l, ": go2cs")+2:])
		}
	}
	var wg sync.WaitGroup
	oks := make([]bool, 8)
	for i := range oks {
		wg.Go(func() { defer func() { _, oks[i] = recover().(string) }(); refusedInInitializer() })
	}
	wg.Wait()
	fmt.Println(oks)
	defer fmt.Println("deferred")
	refusedInInitializer()
}
