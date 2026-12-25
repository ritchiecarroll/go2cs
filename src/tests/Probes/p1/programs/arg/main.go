package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resourcegraph/armresourcegraph"
)

type cred struct{}

func (cred) GetToken(ctx context.Context, o policy.TokenRequestOptions) (azcore.AccessToken, error) {
	fmt.Println("token for", o.Scopes)
	return azcore.AccessToken{Token: "t", ExpiresOn: time.Now().Add(time.Hour)}, nil
}

type wire struct{}

func (wire) Do(r *http.Request) (*http.Response, error) {
	b, _ := io.ReadAll(r.Body)
	fmt.Println(r.Method, r.URL, r.Header.Get("Authorization"), string(b))
	body, code := `{"totalRecords":2,"count":2,"resultTruncated":"false","facets":[],"data":[{"name":"a","n":1}]}`, 200
	if bytes.Contains(b, []byte("bad")) {
		body, code = `{"error":{"code":"BadRequest","message":"no such table"}}`, 400
	}
	return &http.Response{StatusCode: code, Status: http.StatusText(code), Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader([]byte(body))), Request: r}, nil
}

func main() {
	d := time.Date(2026, 12, 24, 20, 15, 7, 0, time.UTC)
	iv := armresourcegraph.DateTimeInterval{Start: to.Ptr(d), End: to.Ptr(d.AddDate(0, 0, 1))}
	b, err := json.Marshal(iv)
	fmt.Println(string(b), err)
	var back armresourcegraph.DateTimeInterval
	fmt.Println(json.Unmarshal(b, &back), back.Start, back.End)
	fmt.Println(json.Unmarshal([]byte(`{"start":"2026-13-01"}`), &back))

	c, err := armresourcegraph.NewClient(cred{}, &arm.ClientOptions{ClientOptions: policy.ClientOptions{Transport: wire{}, Retry: policy.RetryOptions{MaxRetries: -1}}})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, q := range []string{"Resources | take 2", "bad"} {
		r, err := c.Resources(context.Background(), armresourcegraph.QueryRequest{Query: to.Ptr(q), Subscriptions: []*string{to.Ptr("s1")}}, nil)
		if err != nil {
			var e *azcore.ResponseError
			fmt.Printf("%T\n%v\n", err, err)
			_ = e
			continue
		}
		fmt.Println(*r.TotalRecords, *r.Count, *r.ResultTruncated, r.Data)
	}
}
