// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using iter = iter_package;
using rand = go.math.rand.v2.rand_package;
using static slices_package;
using testing = testing_package;
using go.math.rand.v2;

partial class slices_test_package {

public static void TestAll(ж<testing.T> t) {
    var sᴷ = new stackAppend<nint>();

    for (nint size = 0; size < 10; size++) {
        slice<nint> s = default;
        foreach (var i in range(size)) {
            s = append(sᴷ, s, i);
        }
        nint ei = 0;
        nint ev = 0;
        nint cnt = 0;
        // for i, v := range All(s)
        var seqᴛ1 = All<slice<nint>, nint>(s);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestAll-range1")] (nint i, nint v) => {
            rangeᴛ1.Enter();
            if (i != ei || v != ev) {
                t.Errorf("at iteration %d got %d, %d want %d, %d", cnt, i, v, ei, ev);
            }
            ei++;
            ev++;
            cnt++;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (cnt != size) {
            t.Errorf("read %d values expected %d", cnt, size);
        }
    }
}

public static void TestBackward(ж<testing.T> t) {
    var sᴷ = new stackAppend<nint>();

    for (nint size = 0; size < 10; size++) {
        slice<nint> s = default;
        foreach (var i in range(size)) {
            s = append(sᴷ, s, i);
        }
        nint ei = size - 1;
        nint ev = size - 1;
        nint cnt = 0;
        // for i, v := range Backward(s)
        var seqᴛ1 = Backward<slice<nint>, nint>(s);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestBackward-range1")] (nint i, nint v) => {
            rangeᴛ1.Enter();
            if (i != ei || v != ev) {
                t.Errorf("at iteration %d got %d, %d want %d, %d", cnt, i, v, ei, ev);
            }
            ei--;
            ev--;
            cnt++;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (cnt != size) {
            t.Errorf("read %d values expected %d", cnt, size);
        }
    }
}

public static void TestValues(ж<testing.T> t) {
    var sᴷ = new stackAppend<nint>();

    for (nint size = 0; size < 10; size++) {
        slice<nint> s = default;
        foreach (var i in range(size)) {
            s = append(sᴷ, s, i);
        }
        nint ev = 0;
        nint cnt = 0;
        // for v := range Values(s)
        var seqᴛ1 = Values<slice<nint>, nint>(s);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([GoFunc("TestValues-range1")] (nint v) => {
            rangeᴛ1.Enter();
            if (v != ev) {
                t.Errorf("at iteration %d got %d want %d", cnt, v, ev);
            }
            ev++;
            cnt++;
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (cnt != size) {
            t.Errorf("read %d values expected %d", cnt, size);
        }
    }
}

internal static void testSeq(Func<nint, bool> yield) {
    for (nint i = 0; i < 10; i += 2) {
        if (!yield(i)) {
            return;
        }
    }
}

internal static slice<nint> testSeqResult = [0, 2, 4, 6, 8];

public static void TestAppendSeq(ж<testing.T> t) {
    var s = AppendSeq<slice<nint>, nint>(slice<nint>([1, 2]), new iter.Seq<nint>(testSeq));
    var want = appendꓸꓸꓸ(slice<nint>([1, 2]), testSeqResult);
    if (!Equal<slice<nint>, nint>(s, want)) {
        t.Errorf("got %v, want %v", s, want);
    }
}

public static void TestCollect(ж<testing.T> t) {
    var s = Collect<nint>(new iter.Seq<nint>(testSeq));
    var want = testSeqResult;
    if (!Equal<slice<nint>, nint>(s, want)) {
        t.Errorf("got %v, want %v", s, want);
    }
}

internal static slice<slice<@string>> iterTests;
internal static void initᴛiterTests() { iterTests = [
    default,
    ["a"],
    ["a", "b"],
    ["b", "a"],
    strs[..]
]; }

public static void TestValuesAppendSeq(ж<testing.T> t) {
    foreach (var (_, prefix) in range(iterTests)) {
        foreach (var (_, s) in range(iterTests)) {
            var got = AppendSeq(prefix, Values<slice<@string>, @string>(s));
            var want = appendꓸꓸꓸ(prefix, s);
            if (!Equal<slice<@string>, @string>(got, want)) {
                t.Errorf("AppendSeq(%v, Values(%v)) == %v, want %v", prefix, s, got, want);
            }
        }
    }
}

public static void TestValuesCollect(ж<testing.T> t) {
    foreach (var (_, s) in range(iterTests)) {
        var got = Collect(Values<slice<@string>, @string>(s));
        if (!Equal<slice<@string>, @string>(got, s)) {
            t.Errorf("Collect(Values(%v)) == %v, want %v", s, got, s);
        }
    }
}

public static void TestSorted(ж<testing.T> t) {
    var s = Sorted(Values<slice<nint>, nint>(ints[..]));
    if (!IsSorted<slice<nint>, nint>(s)) {
        t.Errorf("sorted %v", ints.Clone());
        t.Errorf("   got %v", s);
    }
}

public static void TestSortedFunc(ж<testing.T> t) {
    var s = SortedFunc(Values<slice<nint>, nint>(ints[..]), [GoFunc("TestSortedFunc.func1")] (nint a, nint b) => a - b);
    if (!IsSorted<slice<nint>, nint>(s)) {
        t.Errorf("sorted %v", ints.Clone());
        t.Errorf("   got %v", s);
    }
}

public static void TestSortedStableFunc(ж<testing.T> t) {
    nint n = 1000;
    nint m = 100;
    var data = new intPairs(n);
    foreach (var i in range(len(data))) {
        data[i].a = rand.IntN(m);
    }
    data.initB();

    var s = (intPairs)SortedStableFunc<intPair>(Values<intPairs, intPair>(data), intPairCmp);
    if (!IsSortedFunc<intPairs, intPair>(s, intPairCmp)) {
        t.Errorf("SortedStableFunc didn't sort %d ints", n);
    }
    if (!s.inOrder(false)) {
        t.Errorf("SortedStableFunc wasn't stable on %d ints", n);
    }

    // iterVal converts a Seq2 to a Seq.
    [GoFunc("TestSortedStableFunc.func1")] iter.Seq<intPair> iterVal(iter.Seq2<nint, intPair> seq) => (iter.Seq<intPair>)([GoFunc("TestSortedStableFunc.func1.1")] (Func<intPair, bool> yield) => {
            // for _, v := range seq
            var rangeᴛ1 = new golib.RangeFuncState();
            nint nextᴛ1 = default;
            seq([GoFunc("TestSortedStableFunc.func1.1-range1")] (nint _, intPair v) => {
                rangeᴛ1.Enter();
                if (!yield(v)) {
                    nextᴛ1 = -1;
                    return rangeᴛ1.Break();
                }
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (nextᴛ1 == -1) {
                return;
            }
        });

    s = (intPairs)SortedStableFunc<intPair>(iterVal(Backward<intPairs, intPair>(data)), intPairCmp);
    if (!IsSortedFunc<intPairs, intPair>(s, intPairCmp)) {
        t.Errorf("SortedStableFunc didn't sort %d reverse ints", n);
    }
    if (!s.inOrder(true)) {
        t.Errorf("SortedStableFunc wasn't stable on %d reverse ints", n);
    }
}

internal partial struct TestChunk_cases /*dyn*/ {
    internal @string name;
    internal slice<nint> s;
    internal nint n;
    internal slice<slice<nint>> chunks;
}

public static void TestChunk(ж<testing.T> t) {
    var cases = slice<TestChunk_cases>([
        new(
            name: "nil",
            s: default,
            n: 1,
            chunks: default
        ),
        new(
            name: "empty",
            s: [],
            n: 1,
            chunks: default
        ),
        new(
            name: "short",
            s: [1, 2],
            n: 3,
            chunks: [[1, 2]]
        ),
        new(
            name: "one",
            s: [1, 2],
            n: 2,
            chunks: [[1, 2]]
        ),
        new(
            name: "even",
            s: [1, 2, 3, 4],
            n: 2,
            chunks: [[1, 2], [3, 4]]
        ),
        new(
            name: "odd",
            s: [1, 2, 3, 4, 5],
            n: 2,
            chunks: [[1, 2], [3, 4], [5]]
        )
    ]);

    foreach (var (_, vᴛ1) in range(cases)) {
        ref var tc = ref heap(new TestChunk_cases(), out var Ꮡtc);
        tc = vᴛ1;

        var tcʗ1 = tc;
        t.Run(tc.name, [GoFunc("TestChunk.func1")] (ж<testing.T> tΔ1) => {
            ref var chunks = ref heap<slice<slice<nint>>>(out var Ꮡchunks);
            // for c := range Chunk(tc.s, tc.n)
            var seqᴛ1 = Chunk<slice<nint>, nint>(tcʗ1.s, tcʗ1.n);
            var rangeᴛ1 = new golib.RangeFuncState();
            seqᴛ1([GoFunc("TestChunk.func1-range1")] (slice<nint> c) => {
                rangeᴛ1.Enter();
                Ꮡchunks.ValueSlot = append(Ꮡchunks.ValueSlot, c);
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();

            if (!chunkEqual<slice<nint>, nint>(Ꮡchunks.ValueSlot, tcʗ1.chunks)) {
                tΔ1.Errorf("Chunk(%v, %d) = %v, want %v", tcʗ1.s, tcʗ1.n, Ꮡchunks.ValueSlot, tcʗ1.chunks);
            }

            if (len(Ꮡchunks.ValueSlot) == 0) {
                return;
            }

            // Verify that appending to the end of the first chunk does not
            // clobber the beginning of the next chunk.
            var s = Clone<slice<nint>, nint>(tcʗ1.s);
            Ꮡchunks.ValueSlot[0] = append(Ꮡchunks.ValueSlot[0], (nint)(-1));
            if (!Equal<slice<nint>, nint>(s, tcʗ1.s)) {
                tΔ1.Errorf("slice was clobbered: %v, want %v", s, tcʗ1.s);
            }
        });
    }
}

internal partial struct TestChunkPanics_type /*dyn*/ {
    internal @string name;
    internal slice<EmptyStruct> x;
    internal nint n;
}

public static void TestChunkPanics(ж<testing.T> t) {
    foreach (var (_, vᴛ1) in range(slice<TestChunkPanics_type>([
        new(
            name: "cannot be less than 1",
            x: new slice<EmptyStruct>(0),
            n: 0
        )
    ]))) {
        ref var test = ref heap(new TestChunkPanics_type(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        if (!panics([GoFunc("TestChunkPanics.func1")] () => {
            _ = Chunk<slice<EmptyStruct>, EmptyStruct>(testʗ1.x, testʗ1.n);
        })) {
            t.Errorf("Chunk %s: got no panic, want panic", test.name);
        }
    }
}

public static void TestChunkRange(ж<testing.T> t) {
    // Verify Chunk iteration can be stopped.
    ref var got = ref heap<slice<slice<nint>>>(out var Ꮡgot);
    // for c := range Chunk([]int{…}, 2)
    var seqᴛ1 = Chunk<slice<nint>, nint>(slice<nint>([1, 2, 3, 4, -100]), 2);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("TestChunkRange-range1")] (slice<nint> c) => {
        rangeᴛ1.Enter();
        if (len(Ꮡgot.ValueSlot) == 2) {
            // Found enough values, break early.
            return rangeᴛ1.Break();
        }

        Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, c);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    var want = slice<slice<nint>>([[1, 2], [3, 4]]); if (!chunkEqual<slice<nint>, nint>(got, want)) {
        t.Errorf("Chunk iteration did not stop, got %v, want %v", got, want);
    }
}

internal static bool chunkEqual<Slice, E>(slice<Slice> s1, slice<Slice> s2)
    where Slice : /* ~[]E */ ISlice<E>, ISupportMake<Slice>, ISliceWrap<Slice, E>, new()
{
    return EqualFunc<slice<Slice>, slice<Slice>, Slice, Slice>(s1, s2, Equal<Slice, E>);
}

} // end slices_test_package
