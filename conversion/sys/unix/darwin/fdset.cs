// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

internal static void Set⁔(/*this*/ ref FdSet fds, nint fd) {
    fds.Bits[fd / (nint)NFDBITS] |= (int32)(((int32)(1 << (int)((uintptr)fd % (uintptr)NFDBITS))));
}

internal static void Clear⁔(/*this*/ ref FdSet fds, nint fd) {
    fds.Bits[fd / (nint)NFDBITS] &= ~(int32)(((int32)(1 << (int)((uintptr)fd % (uintptr)NFDBITS))));
}

internal static bool IsSet⁔(/*this*/ ref FdSet fds, nint fd) {
    return (fds.Bits[fd / (nint)NFDBITS] & ((int32)(1 << (int)((uintptr)fd % (uintptr)NFDBITS)))) != 0;
}

internal static void Zero⁔(/*this*/ ж<FdSet> Ꮡfds) {
    clear(Ꮡfds.ᏑBits.ΔInlineSlice<int32>()[..]);
}

} // end unix_package
