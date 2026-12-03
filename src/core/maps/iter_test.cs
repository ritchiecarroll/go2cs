// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using slices = slices_package;
using testing = testing_package;
using iter = iter_package;
using static go.maps_package;

partial class maps_internal_test_package {

public static void TestAll(ж<testing.T> t) {
    for (nint size = 0; size < 10; size++) {
        var m = new map<nint, nint>();
        foreach (var i in range(size)) {
            m[i] = i;
        }
        nint cnt = 0;
        // for i, v := range All(m)
        var seqᴛ1 = All<map<nint, nint>, nint, nint>(m);
        var rangeᴛ1 = new golib.RangeFuncState();
        var mʗ1 = m;
        seqᴛ1([GoFunc("TestAll-range1")] (nint i, nint v) => {
            rangeᴛ1.Enter();
            var (v1, ok) = mʗ1[i, ꟷ];
            if (!ok || v != v1) {
                t.Errorf("at iteration %d got %d, %d want %d, %d", cnt, i, v, i, v1);
            }
            cnt++;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (cnt != size) {
            t.Errorf("read %d values expected %d", cnt, size);
        }
    }
}

public static void TestKeys(ж<testing.T> t) {
    for (nint size = 0; size < 10; size++) {
        slice<nint> want = default;
        var m = new map<nint, nint>();
        foreach (var i in range(size)) {
            m[i] = i;
            want = append(want, i);
        }

        ref var got = ref heap<slice<nint>>(out var Ꮡgot);
        // for k := range Keys(m)
        var seqᴛ1 = Keys<map<nint, nint>, nint, nint>(m);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestKeys-range1")] (nint k) => {
            rangeᴛ1.Enter();
            Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, k);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        slices.Sort<slice<nint>, nint>(got);
        if (!slices.Equal<slice<nint>, nint>(got, want)) {
            t.Errorf("Keys(%v) = %v, want %v", m, got, want);
        }
    }
}

public static void TestValues(ж<testing.T> t) {
    for (nint size = 0; size < 10; size++) {
        slice<nint> want = default;
        var m = new map<nint, nint>();
        foreach (var i in range(size)) {
            m[i] = i;
            want = append(want, i);
        }

        ref var got = ref heap<slice<nint>>(out var Ꮡgot);
        // for v := range Values(m)
        var seqᴛ1 = Values<map<nint, nint>, nint, nint>(m);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestValues-range1")] (nint v) => {
            rangeᴛ1.Enter();
            Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, v);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        slices.Sort<slice<nint>, nint>(got);
        if (!slices.Equal<slice<nint>, nint>(got, want)) {
            t.Errorf("Values(%v) = %v, want %v", m, got, want);
        }
    }
}

public static void TestInsert(ж<testing.T> t) {
    var got = new map<nint, nint>{
        [1] = 1,
        [2] = 1
    };
    Insert(got, [GoFunc("TestInsert.func1")] (Func<nint, nint, bool> yield) => {
        for (nint i = 0; i < 10; i += 2) {
            if (!yield(i, i + 1)) {
                return;
            }
        }
    });

    var want = new map<nint, nint>{
        [1] = 1,
        [2] = 1
    };
    foreach (var (i, v) in new map<nint, nint>{
        [0] = 1,
        [2] = 3,
        [4] = 5,
        [6] = 7,
        [8] = 9
    }) {
        want[i] = v;
    }

    if (!Equal<map<nint, nint>, map<nint, nint>, nint, nint>(got, want)) {
        t.Errorf("Insert got: %v, want: %v", got, want);
    }
}

public static void TestCollect(ж<testing.T> t) {
    var m = new map<nint, nint>{
        [0] = 1,
        [2] = 3,
        [4] = 5,
        [6] = 7,
        [8] = 9
    };
    var got = Collect(All<map<nint, nint>, nint, nint>(m));
    if (!Equal<map<nint, nint>, map<nint, nint>, nint, nint>(got, m)) {
        t.Errorf("Collect got: %v, want: %v", got, m);
    }
}

} // end maps_internal_test_package
