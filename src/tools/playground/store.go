// store.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// store keeps the sum of a day's work for all instances, past the end of each. add adds to a day and returns its
// new sum, as one step: two instances that add at the same time both count.
type store interface {
	add(ctx context.Context, day string, work time.Duration) (time.Duration, error)
}

// openStore reads the -count flag: "" (this server alone, until it ends), a file, or firestore:<collection>.
func openStore(where string) (store, error) {
	collection, isFirestore := strings.CutPrefix(where, "firestore:")
	switch {
	case where == "":
		return nil, nil
	case !isFirestore:
		return fileStore(where), nil
	}
	f := &firestore{api: "https://firestore.googleapis.com", metadata: "http://metadata.google.internal", collection: collection}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	project, err := f.ask(ctx, "/computeMetadata/v1/project/project-id")
	f.project = string(project)
	return f, err
}

// fileStore is a folder's file "<path>-<day>", for servers on one machine.
type fileStore string

func (s fileStore) add(_ context.Context, day string, work time.Duration) (time.Duration, error) {
	f, err := os.OpenFile(string(s)+"-"+day, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return 0, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return 0, err
	}
	before, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil && len(data) > 0 {
		return 0, err
	}
	sum := time.Duration(before)*time.Millisecond + work
	_, err = f.WriteAt([]byte(strconv.FormatInt(sum.Milliseconds(), 10)+"\n"), 0)
	return sum, err
}

// firestore is Google's document database, asked over its REST interface. One document a day holds the sum, and
// one write adds to it and answers with the result. The service account needs the role roles/datastore.user in a
// project of its own, and nothing else.
type firestore struct {
	api, metadata, project, collection string

	mu      sync.Mutex
	token   string
	expires time.Time
}

// ask reads a value of the metadata server, which only programs on Google's machines can reach.
func (f *firestore) ask(ctx context.Context, path string) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, f.metadata+path, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Metadata-Flavor", "Google")
	return answered(r)
}

func answered(r *http.Request) ([]byte, error) {
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err == nil && response.StatusCode != http.StatusOK {
		err = fmt.Errorf("%s: %s: %.300s", r.URL.Path, response.Status, body)
	}
	return body, err
}

func (f *firestore) authorize(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if time.Now().Before(f.expires) {
		return f.token, nil
	}
	body, err := f.ask(ctx, "/computeMetadata/v1/instance/service-accounts/default/token")
	if err != nil {
		return "", err
	}
	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &token); err != nil {
		return "", err
	}
	f.token, f.expires = token.AccessToken, time.Now().Add(time.Duration(token.ExpiresIn)*time.Second-time.Minute)
	return f.token, nil
}

func (f *firestore) add(ctx context.Context, day string, work time.Duration) (time.Duration, error) {
	token, err := f.authorize(ctx)
	if err != nil {
		return 0, err
	}
	type object = map[string]any
	database := "projects/" + f.project + "/databases/(default)"
	request, _ := json.Marshal(object{"writes": []object{{
		"update":     object{"name": database + "/documents/" + f.collection + "/" + day, "fields": object{}},
		"updateMask": object{"fieldPaths": []string{}},
		"updateTransforms": []object{{
			"fieldPath": "busyMillis",
			"increment": object{"integerValue": strconv.FormatInt(work.Milliseconds(), 10)},
		}},
	}}})
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, f.api+"/v1/"+database+"/documents:commit", bytes.NewReader(request))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	body, err := answered(r)
	if err != nil {
		return 0, err
	}
	var answer struct {
		WriteResults []struct {
			TransformResults []struct {
				IntegerValue string `json:"integerValue"`
			} `json:"transformResults"`
		} `json:"writeResults"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return 0, err
	}
	if len(answer.WriteResults) != 1 || len(answer.WriteResults[0].TransformResults) != 1 {
		return 0, fmt.Errorf("firestore answered without the sum: %.300s", body)
	}
	sum, err := strconv.ParseInt(answer.WriteResults[0].TransformResults[0].IntegerValue, 10, 64)
	return time.Duration(sum) * time.Millisecond, err
}
