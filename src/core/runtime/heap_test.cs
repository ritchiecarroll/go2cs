// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using testing = testing_package;
// import _ "unsafe" (nothing to initialize)
using static global::go.runtime_internal_test_package;

partial class runtime_test_package {

//go:linkname heapObjectsCanMove runtime.heapObjectsCanMove
/*linkname*/ internal static partial bool heapObjectsCanMove() {
    return global::go.runtime_package.heapObjectsCanMove();
}

public static partial void TestHeapObjectsCanMove(ж<testing.T> t) {
    if (heapObjectsCanMove()) {
        // If this happens (or this test stops building),
        // it will break go4.org/unsafe/assume-no-moving-gc.
        t.Fatalf("heap objects can move!");
    }
}

} // end runtime_test_package
