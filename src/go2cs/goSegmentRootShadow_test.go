// goSegmentRootShadow_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

// A module path with a LATER `go` element emits into a namespace that carries it: github.com/json-iterator/go in
// `go.github.com.json_iterator.go`, cloud.google.com/go/compute/metadata in `go.cloud.google.com.go.compute` (lane
// H's scope read of the top-module target atlas, 2026-12-05). Inside it, every rooted spelling bound its leading
// `go` to that nearer namespace, because rootNamespaceShadowed asked only about `go.go`:
// `using context = go.context_package;` read as `go.cloud.google.com.go.context_package`. compute/metadata built
// from the master converter: 120 CS0234 ('context_package', 'time_package', 'log' in 'go.cloud.google.com.go'),
// 0 with this change.
func TestRootIsShadowedByAGoMemberAtAnyEnclosingLevel(t *testing.T) {
	cases := []struct {
		name            string
		namespace       string
		childNamespaces map[string]bool
		want            bool
	}{
		{
			name:      "a go element at the end of the package's own namespace",
			namespace: "go.github.com.json_iterator.go",
			want:      true,
		},
		{
			name:      "a go element in the middle of the package's own namespace",
			namespace: "go.cloud.google.com.go.compute",
			want:      true,
		},
		{
			name:            "a closure package that puts a go namespace beside one of this namespace's levels",
			namespace:       "go.github.com.acme.lib",
			childNamespaces: map[string]bool{"go.github.com.acme.go": true},
			want:            true,
		},
		{
			name:            "a closure package that puts a go namespace inside this namespace",
			namespace:       "go.github.com.acme.lib",
			childNamespaces: map[string]bool{"go.github.com.acme.lib.go": true},
			want:            true,
		},
		{
			// A deeper `go` namespace is no binder for this file: lookup walks OUTWARD from the file's namespace.
			name:            "a go namespace below a sibling is not an enclosing member",
			namespace:       "go.github.com.acme.lib",
			childNamespaces: map[string]bool{"go.github.com.acme.other.go": true},
			want:            false,
		},
		{
			name:      "golang is not go",
			namespace: "go.golang.org.x.crypto",
			want:      false,
		},
		{
			name:            "golang beside the namespace is not go either",
			namespace:       "go.golang.org.x.crypto",
			childNamespaces: map[string]bool{"go.golang.org.x.net": true, "go.golang": true},
			want:            false,
		},
		{
			name:      "the root alone is not shadowed",
			namespace: "go",
			want:      false,
		},
		{
			name:      "an unshadowed stdlib namespace",
			namespace: "go.crypto.cipher",
			want:      false,
		},
		{
			name:      "a go/* package's own namespace, as before",
			namespace: "go.go.token",
			want:      true,
		},
		{
			name:            "go/* in the closure, as before",
			namespace:       "go.@internal.fuzz",
			childNamespaces: map[string]bool{"go.go": true},
			want:            true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setShadowState(t, tc.namespace, tc.childNamespaces)

			if got := rootNamespaceShadowed(); got != tc.want {
				t.Errorf("rootNamespaceShadowed() in %q with children %v = %v, want %v", tc.namespace, tc.childNamespaces, got, tc.want)
			}
		})
	}

	// The spelling every caller takes from it.
	setShadowState(t, "go.cloud.google.com.go.compute", nil)

	if got, want := rootQualified("context_package"), "global::go.context_package"; got != want {
		t.Errorf("rootQualified under a go element = %q, want %q", got, want)
	}
}
