// routes_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// With the page on another host, that page and no other may ask, and the server gives out no page of its own.
func TestRoutes(t *testing.T) {
	const page = "https://play.example.com"
	for _, test := range []struct {
		page, method, path, origin string
		code                       int
	}{
		{"", "GET", "/", "", 200},
		{"", "POST", "/api/format", "https://playground.test", 200}, // its own page
		{"", "POST", "/api/format", page, 403},
		{page, "GET", "/", "", 302},
		{page, "GET", "/app.js", "", 404},
		{page, "GET", "/examples/index.json", "", 404},
		{page, "GET", "/api/health", page, 200},
		{page, "POST", "/api/format", page, 200},
		{page, "POST", "/api/format", "https://evil.example.com", 403},
		{page, "POST", "/api/format", "http://play.example.com", 403},
	} {
		s := &server{image: t.TempDir(), limits: newLimits(time.Hour, time.Hour, false, nil)}
		handler, err := s.routes(test.page)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(test.method, "https://playground.test"+test.path, strings.NewReader("package main\n"))
		if test.origin != "" {
			r.Header.Set("Origin", test.origin)
			site := "cross-site"
			if test.origin == "https://playground.test" {
				site = "same-origin"
			}
			r.Header.Set("Sec-Fetch-Site", site)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if allowed := w.Header().Get("Access-Control-Allow-Origin"); w.Code != test.code || allowed != test.page {
			t.Errorf("%+v: code %d, allowed origin %q", test, w.Code, allowed)
		}
	}
	if _, err := (&server{limits: newLimits(time.Hour, time.Hour, false, nil)}).routes("play.example.com"); err == nil {
		t.Error("an address without https:// was accepted")
	}
}
