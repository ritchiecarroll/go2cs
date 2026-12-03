// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal.runtime;

using atomic = go.@internal.runtime.atomic_package;
using testing = testing_package;
using go.@internal.runtime;

partial class atomic_test_package {

public static void TestXchg8(ж<testing.T> t) {
    ref var a = ref heap(new array<uint8>(16), out var Ꮡa);
    foreach (var i in range(len(a))) {
        var next = (uint8)(i + 50);
        a[i] = next;
    }
    var b = a.Clone();

    // Compare behavior against non-atomic implementation. Expect the operation
    // to work at any byte offset and to not clobber neighboring values.
    foreach (var i in range(len(a))) {
        var next = (uint8)(i + 100);
        var pa = atomic.Xchg8(Ꮡa.at<uint8>(i), next);
        var pb = b[i];
        b[i] = next;
        if (pa != pb) {
            t.Errorf("atomic.Xchg8(a[%d]); %d != %d", i, pa, pb);
        }
        if (a != b) {
            t.Errorf("after atomic.Xchg8(a[%d]); %d != %d", i, a.Clone(), b.Clone());
        }
        if (t.Failed()) {
            break;
        }
    }
}

public static void BenchmarkXchg8(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var x = ref heap(new array<uint8>(512), out var Ꮡx); // give byte its own cache line
    sink = Ꮡx;
    for (nint i = 0; i < b.N; i++) {
        atomic.Xchg8(Ꮡx.at<uint8>(255), (uint8)i);
    }
}

public static void BenchmarkXchg8Parallel(ж<testing.B> b) {
    ref var x = ref heap(new array<uint8>(512), out var Ꮡx); // give byte its own cache line
    sink = Ꮡx;
    b.RunParallel([GoFunc("BenchmarkXchg8Parallel.func1")] (ж<testing.PB> pb) => {
        var i = (uint8)0;
        while (pb.Next()) {
            atomic.Xchg8(Ꮡx.at<uint8>(255), i);
            i++;
        }
    });
}

} // end atomic_test_package
