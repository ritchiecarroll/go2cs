// Copyright 2018, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class value_package {

partial struct Pointer {
    internal @unsafe.Pointer p;
    internal reflect.Type t;
}

public static Pointer PointerOf(reflect.Value v) {
    return new Pointer((@unsafe.Pointer)v.Pointer(), v.Type());
}

internal static bool IsNil⁔(/*this*/ Pointer p) {
    return p.p == nil;
}

internal static uintptr Uintptr⁔(/*this*/ Pointer p) {
    return (uintptr)p.p;
}

} // end value_package
