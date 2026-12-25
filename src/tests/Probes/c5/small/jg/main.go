package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/google/go-github/v89/github"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var in map[string]any
			json.NewDecoder(r.Body).Decode(&in)
			fmt.Println("server:", in["title"], in["labels"])
			w.WriteHeader(201)
			fmt.Fprint(w, `{"number":8,"title":"made"}`)
			return
		}
		fmt.Println("server:", r.Method, r.URL.RawQuery, r.Header.Get("Accept"), r.Header.Get("Authorization"))
		w.Header().Set("Link", `<http://x/repos/o/r/issues?page=3>; rel="next", <http://x/repos/o/r/issues?page=9>; rel="last"`)
		w.Header().Set("X-RateLimit-Remaining", "41")
		fmt.Fprint(w, `[{"number":7,"title":"seven","state":"open","labels":[{"name":"bug"}],"created_at":"2026-12-24T08:00:00Z","user":{"login":"gopher"}}]`)
	})
	mux.HandleFunc("/repos/o/none", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		fmt.Fprint(w, `{"message":"Not Found","documentation_url":"d"}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base, _ := url.Parse(server.URL + "/")
	client := newClient(base)
	ctx := context.Background()
	issues, resp, err := client.Issues.ListByRepo(ctx, "o", "r", &github.IssueListByRepoOptions{State: "open", Labels: []string{"a", "b"}, ListOptions: github.ListOptions{Page: 2, PerPage: 30}})
	fmt.Println(len(issues), err)
	if err != nil {
		return
	}
	fmt.Println(resp.NextPage, resp.LastPage, resp.Rate.Remaining)
	i := issues[0]
	fmt.Println(i.GetNumber(), i.GetTitle(), i.GetUser().GetLogin(), i.Labels[0].GetName(), i.GetCreatedAt())
	fmt.Println(github.Stringify(i))
	_, _, err = client.Repositories.Get(ctx, "o", "none")
	var ge *github.ErrorResponse
	fmt.Println(errors.As(err, &ge), ge.Message, ge.Response.StatusCode)
}
