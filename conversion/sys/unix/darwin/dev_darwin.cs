// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

public static uint32 Major(uint64 dev) {
    return (uint32)((dev >> 24) & 0xff);
}

public static uint32 Minor(uint64 dev) {
    return (uint32)(dev & 0xffffff);
}

public static uint64 Mkdev(uint32 major, uint32 minor) {
    return ((uint64)major << 24) | (uint64)minor;
}

} // end unix_package
