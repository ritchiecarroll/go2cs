// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

internal static (nint ret, bool supported) vgetrandom(slice<byte> p, uint32 flags) {
    return (-1, false);
}

} // end unix_package
