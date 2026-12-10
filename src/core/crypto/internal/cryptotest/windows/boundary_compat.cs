// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//go:build !linux && !darwin
namespace go.crypto.@internal;

using testing = testing_package;

partial class cryptotest_package {

// BoundarySlices allocates a pair of slices of the given size.
//
// On this platform, the slices are not special.
public static (slice<byte> start, slice<byte> end) BoundarySlices(ж<testing.T> t, nint size) {
    return (new slice<byte>(size), new slice<byte>(size));
}

} // end cryptotest_package
