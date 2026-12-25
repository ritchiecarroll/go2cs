package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/httprc/v3/errsink"
	"github.com/lestrrat-go/httprc/v3/tracesink"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"a":1}`) }))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cl := httprc.NewClient(httprc.WithErrorSink(errsink.NewNop()), httprc.WithTraceSink(tracesink.NewNop()))
	ctrl, err := cl.Start(ctx)
	if err != nil {
		fmt.Println("start", err)
		return
	}
	r, err := httprc.NewResource[map[string]int](srv.URL, httprc.JSONTransformer[map[string]int]())
	if err != nil {
		fmt.Println("resource", err)
		return
	}
	fmt.Println(ctrl.Add(ctx, r))
	fmt.Println(r.Ready(ctx))
	fmt.Println(r.Resource())
}
