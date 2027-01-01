// limits_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

// google is a stand-in for the metadata server and for Firestore's documents:commit.
func google(t *testing.T) (*firestore, map[string]int64) {
	sums := map[string]int64{}
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("GET /computeMetadata/v1/instance/service-accounts/default/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Metadata-Flavor") != "Google" {
			t.Error("asked for a token without the Metadata-Flavor header")
		}
		fmt.Fprint(w, `{"access_token":"secret","expires_in":3599,"token_type":"Bearer"}`)
	})
	mux.HandleFunc("POST /v1/projects/p/databases/(default)/documents:commit", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		var request struct {
			Writes []struct {
				Update           struct{ Name string }
				UpdateMask       struct{ FieldPaths []string }
				UpdateTransforms []struct {
					FieldPath string
					Increment struct{ IntegerValue string }
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Writes) != 1 || request.Writes[0].UpdateMask.FieldPaths == nil {
			t.Errorf("not one masked write: %+v %v", request, err)
			return
		}
		write := request.Writes[0]
		by, err := strconv.ParseInt(write.UpdateTransforms[0].Increment.IntegerValue, 10, 64)
		if err != nil || write.UpdateTransforms[0].FieldPath != "busyMillis" {
			t.Errorf("not an increment of busyMillis: %+v", write)
		}
		mu.Lock()
		defer mu.Unlock()
		sums[write.Update.Name] += by
		fmt.Fprintf(w, `{"writeResults":[{"updateTime":"x","transformResults":[{"integerValue":"%d"}]}],"commitTime":"x"}`, sums[write.Update.Name])
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return &firestore{api: server.URL, metadata: server.URL, project: "p", collection: "days"}, sums
}

func TestBothStoresAddAsOneStep(t *testing.T) {
	inGoogle, sums := google(t)
	for name, s := range map[string]store{"file": fileStore(filepath.Join(t.TempDir(), "day")), "firestore": inGoogle} {
		var all sync.WaitGroup
		for range 20 {
			all.Go(func() {
				if _, err := s.add(context.Background(), "2026-12-30", 1500*time.Millisecond); err != nil {
					t.Error(name, err)
				}
			})
		}
		all.Wait()
		if sum, err := s.add(context.Background(), "2026-12-30", 0); err != nil || sum != 30*time.Second {
			t.Errorf("%s: %v %v, not 30s", name, sum, err)
		}
		if sum, _ := s.add(context.Background(), "2026-12-31", 0); sum != 0 {
			t.Errorf("%s: another day has %v", name, sum)
		}
	}
	if sums["projects/p/databases/(default)/documents/days/2026-12-30"] != 30000 {
		t.Error(sums)
	}
}

// visit is a request that works for a while, unless it is refused.
func visit(l *limits, work time.Duration) string {
	refusal := ""
	handler := l.metered(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var leave func()
		if leave, refusal = l.enter(r); refusal == "" {
			time.Sleep(work)
			leave()
		}
	}))
	r := httptest.NewRequest("POST", "/", nil)
	handler.ServeHTTP(httptest.NewRecorder(), r)
	return refusal
}

func TestTheDayIsSharedAndOutlivesAServer(t *testing.T) {
	s := fileStore(filepath.Join(t.TempDir(), "day"))
	start := func() *limits { return newLimits(500*time.Millisecond, time.Hour, false, s) }
	if refusal := visit(start(), 300*time.Millisecond); refusal != "" {
		t.Fatal("the first server refused:", refusal)
	}
	// The first server is gone. The second knows of its work, and has 200 ms left.
	if refusal := visit(start(), 300*time.Millisecond); refusal != "" {
		t.Fatal("the second server refused:", refusal)
	}
	if refusal := visit(start(), 0); refusal != refusedDay {
		t.Fatalf("the third server said %q, though the day is used up", refusal)
	}
}

type broken struct{}

func (broken) add(context.Context, string, time.Duration) (time.Duration, error) {
	return 0, errors.New("no answer")
}

func TestWithoutTheStoreAServerCloses(t *testing.T) {
	l := newLimits(time.Hour, time.Hour, false, broken{})
	if refusal := visit(l, 0); refusal != "" {
		t.Fatal("a server without its store must go on for a while, and refused:", refusal)
	}
	l.alone = maxAlone
	if refusal := visit(l, 0); refusal != refusedDay {
		t.Fatalf("after %v without its store a server said %q", maxAlone, refusal)
	}
}

func TestOverlappingRequestsCountOnce(t *testing.T) {
	l := newLimits(time.Hour, time.Hour, false, nil)
	var all sync.WaitGroup
	for range maxPerVisitor {
		all.Go(func() { visit(l, 200*time.Millisecond) })
	}
	all.Wait()
	if l.used < 190*time.Millisecond || l.used > 300*time.Millisecond {
		t.Errorf("two requests of 200 ms at the same time count as %v", l.used)
	}
}

func TestAVisitorCannotChooseAnAddress(t *testing.T) {
	l := newLimits(time.Hour, time.Hour, true, nil)
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-Forwarded-For", "10.0.0.1, 203.0.113.7")
	if a := l.address(r); a != "203.0.113.7" {
		t.Error(a)
	}
	r.Header.Set("X-Forwarded-For", "2001:db8:1:2:aaaa::1")
	if a := l.address(r); a != "2001:db8:1:2::" {
		t.Error(a)
	}
}
