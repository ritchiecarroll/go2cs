package main

import (
	"net/url"

	"github.com/google/go-github/v89/github"
)

func newClient(base *url.URL) *github.Client {
	u := base.String()
	c, err := github.NewClient(github.WithAuthToken("t"), github.WithURLs(&u, &u))
	if err != nil {
		panic(err)
	}
	return c
}
