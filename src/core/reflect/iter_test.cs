// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using iter = iter_package;
using maps = maps_package;
using Δreflect = reflect_package;
using static reflect_package;
using Δtesting = testing_package;
using static global::go.reflect_internal_test_package;

partial class reflect_test_package {

partial struct N /*num:int8*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string seqˢ => ref seqˢᵇ;
private static readonly @string seqˢᵇ = "Seq"u8;

internal partial struct TestValueSeq_tests /*dyn*/ {
    internal @string name;
    internal Δreflect.Value val;
    internal Action<ж<Δtesting.T>, iter.Seq<Δreflect.Value>> check;
}

public static void TestValueSeq(ж<Δtesting.T> t) {
    var m = new map<@string, nint>{
        ["1"] = 1,
        ["2"] = 2,
        ["3"] = 3,
        ["4"] = 4
    };
    var c = new channel<nint>(3);
    foreach (var i in range(3)) {
        c.ᐸꟷ(i);
    }
    close(c);
        var mʗ1 = m;





    var tests = new TestValueSeq_tests[]{
        new("int", ValueOf((nint)4), [GoFunc("TestValueSeq.func1")] (ж<Δtesting.T> tΔ1, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ1 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func1-range1")] (Δreflect.Value v) => {
                rangeᴛ1.Enter();
                if (v.Int() != i) {
                    var evalᴛ1 = v.Int();
                    tΔ1.Fatalf("got %d, want %d", evalᴛ1, i);
                }
                i++;
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (i != 4) {
                tΔ1.Fatalf("should loop four times");
            }
        }),
        new("int8", ValueOf((int8)4), [GoFunc("TestValueSeq.func2")] (ж<Δtesting.T> tΔ2, iter.Seq<Δreflect.Value> s) => {
            var i = (int8)0;
            // for v := range s
            var rangeᴛ2 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func2-range1")] (Δreflect.Value v) => {
                rangeᴛ2.Enter();
                if (v.Interface()._<int8>() != i) {
                    var evalᴛ2 = v.Int();
                    tΔ2.Fatalf("got %d, want %d", evalᴛ2, i);
                }
                i++;
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (i != 4) {
                tΔ2.Fatalf("should loop four times");
            }
        }),
        new("uint", ValueOf((uint64)4), [GoFunc("TestValueSeq.func3")] (ж<Δtesting.T> tΔ3, iter.Seq<Δreflect.Value> s) => {
            var i = (uint64)0;
            // for v := range s
            var rangeᴛ3 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func3-range1")] (Δreflect.Value v) => {
                rangeᴛ3.Enter();
                if (v.Uint() != i) {
                    var evalᴛ3 = v.Uint();
                    tΔ3.Fatalf("got %d, want %d", evalᴛ3, i);
                }
                i++;
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            if (i != 4) {
                tΔ3.Fatalf("should loop four times");
            }
        }),
        new("uint8", ValueOf((uint8)4), [GoFunc("TestValueSeq.func4")] (ж<Δtesting.T> tΔ4, iter.Seq<Δreflect.Value> s) => {
            var i = (uint8)0;
            // for v := range s
            var rangeᴛ4 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func4-range1")] (Δreflect.Value v) => {
                rangeᴛ4.Enter();
                if (v.Interface()._<uint8>() != i) {
                    var evalᴛ4 = v.Int();
                    tΔ4.Fatalf("got %d, want %d", evalᴛ4, i);
                }
                i++;
                return rangeᴛ4.Continue();
            });
            rangeᴛ4.Exit();
            if (i != 4) {
                tΔ4.Fatalf("should loop four times");
            }
        }),
        new("*[4]int", ValueOf(Ꮡ(array<nint>([1, 2, 3, 4]))), [GoFunc("TestValueSeq.func5")] (ж<Δtesting.T> tΔ5, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ5 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func5-range1")] (Δreflect.Value v) => {
                rangeᴛ5.Enter();
                if (v.Int() != i) {
                    var evalᴛ5 = v.Int();
                    tΔ5.Fatalf("got %d, want %d", evalᴛ5, i);
                }
                i++;
                return rangeᴛ5.Continue();
            });
            rangeᴛ5.Exit();
            if (i != 4) {
                tΔ5.Fatalf("should loop four times");
            }
        }),
        new("[4]int", ValueOf(array<nint>([1, 2, 3, 4])), [GoFunc("TestValueSeq.func6")] (ж<Δtesting.T> tΔ6, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ6 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func6-range1")] (Δreflect.Value v) => {
                rangeᴛ6.Enter();
                if (v.Int() != i) {
                    var evalᴛ6 = v.Int();
                    tΔ6.Fatalf("got %d, want %d", evalᴛ6, i);
                }
                i++;
                return rangeᴛ6.Continue();
            });
            rangeᴛ6.Exit();
            if (i != 4) {
                tΔ6.Fatalf("should loop four times");
            }
        }),
        new("[]int", ValueOf(slice<nint>([1, 2, 3, 4])), [GoFunc("TestValueSeq.func7")] (ж<Δtesting.T> tΔ7, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ7 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func7-range1")] (Δreflect.Value v) => {
                rangeᴛ7.Enter();
                if (v.Int() != i) {
                    var evalᴛ7 = v.Int();
                    tΔ7.Fatalf("got %d, want %d", evalᴛ7, i);
                }
                i++;
                return rangeᴛ7.Continue();
            });
            rangeᴛ7.Exit();
            if (i != 4) {
                tΔ7.Fatalf("should loop four times");
            }
        }),
        new("string", ValueOf("12语言"), [GoFunc("TestValueSeq.func8")] (ж<Δtesting.T> tΔ8, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            var indexes = slice<int64>([0, 1, 2, 5]);
            // for v := range s
            var rangeᴛ8 = new golib.RangeFuncState();
            var indexesʗ1 = indexes;
            s([GoFunc("TestValueSeq.func8-range1")] (Δreflect.Value v) => {
                rangeᴛ8.Enter();
                if (v.Int() != indexesʗ1[(nint)(i)]) {
                    var evalᴛ8 = v.Int();
                    tΔ8.Fatalf("got %d, want %d", evalᴛ8, indexesʗ1[(nint)(i)]);
                }
                i++;
                return rangeᴛ8.Continue();
            });
            rangeᴛ8.Exit();
            if (i != 4) {
                tΔ8.Fatalf("should loop four times");
            }
        }),
        new("map[string]int", ValueOf(m), [GoFunc("TestValueSeq.func9")] (ж<Δtesting.T> tΔ9, iter.Seq<Δreflect.Value> s) => {
            var copy = maps.Clone<map<@string, nint>, @string, nint>(mʗ1);
            // for v := range s
            var rangeᴛ9 = new golib.RangeFuncState();
            var copyʗ1 = copy;
            s([GoFunc("TestValueSeq.func9-range1")] (Δreflect.Value v) => {
                rangeᴛ9.Enter();
                var (_, ok) = copyʗ1[v.String(), ꟷ]; if (!ok) {
                    var evalᴛ9 = v.Interface();
                    tΔ9.Fatalf("unexpected %v", evalᴛ9);
                }
                var evalᴛ10 = v.String();
                delete(copyʗ1, evalᴛ10);
                return rangeᴛ9.Continue();
            });
            rangeᴛ9.Exit();
            if (len(copy) != 0) {
                tΔ9.Fatalf("should loop four times");
            }
        }),
        new("chan int", ValueOf(c), [GoFunc("TestValueSeq.func10")] (ж<Δtesting.T> tΔ10, iter.Seq<Δreflect.Value> s) => {
            nint i = 0;
            var mΔ1 = new map<int64, bool>{
                [0] = false,
                [1] = false,
                [2] = false
            };
            // for v := range s
            var rangeᴛ10 = new golib.RangeFuncState();
            var mʗ2 = mΔ1;
            s([GoFunc("TestValueSeq.func10-range1")] (Δreflect.Value v) => {
                rangeᴛ10.Enter();
                var (b, ok) = mʗ2[v.Int(), ꟷ]; if (!ok || b) {
                    var evalᴛ11 = v.Interface();
                    tΔ10.Fatalf("unexpected %v", evalᴛ11);
                }
                var evalᴛ12 = v.Int();
                mʗ2[evalᴛ12] = true;
                i++;
                return rangeᴛ10.Continue();
            });
            rangeᴛ10.Exit();
            if (i != 3) {
                tΔ10.Fatalf("should loop three times");
            }
        }),
        new("func", ValueOf([GoFunc("TestValueSeq.func11")] (Func<nint, bool> yield) => {
            foreach (var i in range(4)) {
                if (!yield(i)) {
                    return;
                }
            }
        }), [GoFunc("TestValueSeq.func12")] (ж<Δtesting.T> tΔ11, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ11 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func12-range1")] (Δreflect.Value v) => {
                rangeᴛ11.Enter();
                if (v.Int() != i) {
                    var evalᴛ13 = v.Int();
                    tΔ11.Fatalf("got %d, want %d", evalᴛ13, i);
                }
                i++;
                return rangeᴛ11.Continue();
            });
            rangeᴛ11.Exit();
            if (i != 4) {
                tΔ11.Fatalf("should loop four times");
            }
        }),
        new("method", ValueOf(new methodIter()).MethodByName(seqˢ), [GoFunc("TestValueSeq.func13")] (ж<Δtesting.T> tΔ12, iter.Seq<Δreflect.Value> s) => {
            var i = (int64)0;
            // for v := range s
            var rangeᴛ12 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func13-range1")] (Δreflect.Value v) => {
                rangeᴛ12.Enter();
                if (v.Int() != i) {
                    var evalᴛ14 = v.Int();
                    tΔ12.Fatalf("got %d, want %d", evalᴛ14, i);
                }
                i++;
                return rangeᴛ12.Continue();
            });
            rangeᴛ12.Exit();
            if (i != 4) {
                tΔ12.Fatalf("should loop four times");
            }
        }),
        new("type N int8", ValueOf((N)4), [GoFunc("TestValueSeq.func14")] (ж<Δtesting.T> tΔ13, iter.Seq<Δreflect.Value> s) => {
            var i = (N)0;
            // for v := range s
            var rangeᴛ13 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq.func14-range1")] (Δreflect.Value v) => {
                rangeᴛ13.Enter();
                if (v.Int() != (int64)i) {
                    var evalᴛ15 = v.Int();
                    tΔ13.Fatalf("got %d, want %d", evalᴛ15, i);
                }
                i++;
                if (!AreEqual(v.Type(), Δreflect.TypeOf(i))) {
                    var evalᴛ16 = v.Type();
                    var evalᴛ17 = Δreflect.TypeOf(i);
                    tΔ13.Fatalf("got %s, want %s", evalᴛ16, evalᴛ17);
                }
                return rangeᴛ13.Continue();
            });
            rangeᴛ13.Exit();
            if (i != 4) {
                tΔ13.Fatalf("should loop four times");
            }
        })
    }.slice();
    foreach (var (_, tc) in range(tests)) {
        var seq = tc.val.Seq();
        tc.check(t, seq);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string seq2ˢ => ref seq2ˢᵇ;
private static readonly @string seq2ˢᵇ = "Seq2"u8;

internal partial struct TestValueSeq2_tests /*dyn*/ {
    internal @string name;
    internal Δreflect.Value val;
    internal Action<ж<Δtesting.T>, iter.Seq2<Δreflect.Value, Δreflect.Value>> check;
}

public static void TestValueSeq2(ж<Δtesting.T> t) {
    var m = new map<@string, nint>{
        ["1"] = 1,
        ["2"] = 2,
        ["3"] = 3,
        ["4"] = 4
    };
        var mʗ1 = m;





    var tests = new TestValueSeq2_tests[]{
        new("*[4]int", ValueOf(Ꮡ(array<nint>([1, 2, 3, 4]))), [GoFunc("TestValueSeq2.func1")] (ж<Δtesting.T> tΔ1, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (int64)0;
            // for v1, v2 := range s
            var rangeᴛ1 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func1-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ1.Enter();
                if (v1.Int() != i) {
                    var evalᴛ1 = v1.Int();
                    tΔ1.Fatalf("got %d, want %d", evalᴛ1, i);
                }
                i++;
                if (v2.Int() != i) {
                    var evalᴛ2 = v2.Int();
                    tΔ1.Fatalf("got %d, want %d", evalᴛ2, i);
                }
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
            if (i != 4) {
                tΔ1.Fatalf("should loop four times");
            }
        }),
        new("[4]int", ValueOf(array<nint>([1, 2, 3, 4])), [GoFunc("TestValueSeq2.func2")] (ж<Δtesting.T> tΔ2, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (int64)0;
            // for v1, v2 := range s
            var rangeᴛ2 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func2-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ2.Enter();
                if (v1.Int() != i) {
                    var evalᴛ3 = v1.Int();
                    tΔ2.Fatalf("got %d, want %d", evalᴛ3, i);
                }
                i++;
                if (v2.Int() != i) {
                    var evalᴛ4 = v2.Int();
                    tΔ2.Fatalf("got %d, want %d", evalᴛ4, i);
                }
                return rangeᴛ2.Continue();
            });
            rangeᴛ2.Exit();
            if (i != 4) {
                tΔ2.Fatalf("should loop four times");
            }
        }),
        new("[]int", ValueOf(slice<nint>([1, 2, 3, 4])), [GoFunc("TestValueSeq2.func3")] (ж<Δtesting.T> tΔ3, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (int64)0;
            // for v1, v2 := range s
            var rangeᴛ3 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func3-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ3.Enter();
                if (v1.Int() != i) {
                    var evalᴛ5 = v1.Int();
                    tΔ3.Fatalf("got %d, want %d", evalᴛ5, i);
                }
                i++;
                if (v2.Int() != i) {
                    var evalᴛ6 = v2.Int();
                    tΔ3.Fatalf("got %d, want %d", evalᴛ6, i);
                }
                return rangeᴛ3.Continue();
            });
            rangeᴛ3.Exit();
            if (i != 4) {
                tΔ3.Fatalf("should loop four times");
            }
        }),
        new("string", ValueOf("12语言"), [GoFunc("TestValueSeq2.func4")] (ж<Δtesting.T> tΔ4, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => { GoFrame ᒐ = default; try {
            var (next, stop) = iter.Pull2(s);
            var stopʗ1 = stop;
            defer(stopʗ1, ref ᒐ);
            var i = (int64)0;
            foreach (var (j, sΔ1) in (@string)"12语言") {
                var (v1, v2, ok) = next();
                if (!ok) {
                    tΔ4.Fatalf("should loop four times");
                }
                if (v1.Int() != (int64)j) {
                    tΔ4.Fatalf("got %d, want %d", v1.Int(), j);
                }
                if (!AreEqual(v2.Interface(), sΔ1)) {
                    tΔ4.Fatalf("got %v, want %v", v2.Interface(), sΔ1);
                }
                i++;
            }
            if (i != 4) {
                tΔ4.Fatalf("should loop four times");
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("map[string]int", ValueOf(m), [GoFunc("TestValueSeq2.func5")] (ж<Δtesting.T> tΔ5, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var copy = maps.Clone<map<@string, nint>, @string, nint>(mʗ1);
            // for v1, v2 := range s
            var rangeᴛ4 = new golib.RangeFuncState();
            var copyʗ1 = copy;
            s([GoFunc("TestValueSeq2.func5-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ4.Enter();
                var (v, ok) = copyʗ1[v1.String(), ꟷ];
                if (!ok) {
                    var evalᴛ7 = v1.String();
                    tΔ5.Fatalf("unexpected %v", evalᴛ7);
                }
                if (!AreEqual(v, v2.Interface())) {
                    var evalᴛ8 = v2.Interface();
                    tΔ5.Fatalf("got %v, want %d", evalᴛ8, v);
                }
                var evalᴛ9 = v1.String();
                delete(copyʗ1, evalᴛ9);
                return rangeᴛ4.Continue();
            });
            rangeᴛ4.Exit();
            if (len(copy) != 0) {
                tΔ5.Fatalf("should loop four times");
            }
        }),
        new("func", ValueOf([GoFunc("TestValueSeq2.func6")] (Func<nint, nint, bool> f) => {
            foreach (var i in range(4)) {
                f(i, i + 1);
            }
        }), [GoFunc("TestValueSeq2.func7")] (ж<Δtesting.T> tΔ6, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (int64)0;
            // for v1, v2 := range s
            var rangeᴛ5 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func7-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ5.Enter();
                if (v1.Int() != i) {
                    var evalᴛ10 = v1.Int();
                    tΔ6.Fatalf("got %d, want %d", evalᴛ10, i);
                }
                i++;
                if (v2.Int() != i) {
                    var evalᴛ11 = v2.Int();
                    tΔ6.Fatalf("got %d, want %d", evalᴛ11, i);
                }
                return rangeᴛ5.Continue();
            });
            rangeᴛ5.Exit();
            if (i != 4) {
                tΔ6.Fatalf("should loop four times");
            }
        }),
        new("method", ValueOf(new methodIter2()).MethodByName(seq2ˢ), [GoFunc("TestValueSeq2.func8")] (ж<Δtesting.T> tΔ7, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (int64)0;
            // for v1, v2 := range s
            var rangeᴛ6 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func8-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ6.Enter();
                if (v1.Int() != i) {
                    var evalᴛ12 = v1.Int();
                    tΔ7.Fatalf("got %d, want %d", evalᴛ12, i);
                }
                i++;
                if (v2.Int() != i) {
                    var evalᴛ13 = v2.Int();
                    tΔ7.Fatalf("got %d, want %d", evalᴛ13, i);
                }
                return rangeᴛ6.Continue();
            });
            rangeᴛ6.Exit();
            if (i != 4) {
                tΔ7.Fatalf("should loop four times");
            }
        }),
        new("[4]N", ValueOf(array<N>([0, 1, 2, 3])), [GoFunc("TestValueSeq2.func9")] (ж<Δtesting.T> tΔ8, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (N)0;
            // for v1, v2 := range s
            var rangeᴛ7 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func9-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ7.Enter();
                if (v1.Int() != (int64)i) {
                    var evalᴛ14 = v1.Int();
                    tΔ8.Fatalf("got %d, want %d", evalᴛ14, i);
                }
                if (v2.Int() != (int64)i) {
                    var evalᴛ15 = v2.Int();
                    tΔ8.Fatalf("got %d, want %d", evalᴛ15, i);
                }
                i++;
                if (!AreEqual(v2.Type(), Δreflect.TypeOf(i))) {
                    var evalᴛ16 = v2.Type();
                    var evalᴛ17 = Δreflect.TypeOf(i);
                    tΔ8.Fatalf("got %s, want %s", evalᴛ16, evalᴛ17);
                }
                return rangeᴛ7.Continue();
            });
            rangeᴛ7.Exit();
            if (i != 4) {
                tΔ8.Fatalf("should loop four times");
            }
        }),
        new("[]N", ValueOf(slice<N>([1, 2, 3, 4])), [GoFunc("TestValueSeq2.func10")] (ж<Δtesting.T> tΔ9, iter.Seq2<Δreflect.Value, Δreflect.Value> s) => {
            var i = (N)0;
            // for v1, v2 := range s
            var rangeᴛ8 = new golib.RangeFuncState();
            s([GoFunc("TestValueSeq2.func10-range1")] (Δreflect.Value v1, Δreflect.Value v2) => {
                rangeᴛ8.Enter();
                if (v1.Int() != (int64)i) {
                    var evalᴛ18 = v1.Int();
                    tΔ9.Fatalf("got %d, want %d", evalᴛ18, i);
                }
                i++;
                if (v2.Int() != (int64)i) {
                    var evalᴛ19 = v2.Int();
                    tΔ9.Fatalf("got %d, want %d", evalᴛ19, i);
                }
                if (!AreEqual(v2.Type(), Δreflect.TypeOf(i))) {
                    var evalᴛ20 = v2.Type();
                    var evalᴛ21 = Δreflect.TypeOf(i);
                    tΔ9.Fatalf("got %s, want %s", evalᴛ20, evalᴛ21);
                }
                return rangeᴛ8.Continue();
            });
            rangeᴛ8.Exit();
            if (i != 4) {
                tΔ9.Fatalf("should loop four times");
            }
        })
    }.slice();
    foreach (var (_, tc) in range(tests)) {
        var seq = tc.val.Seq2();
        tc.check(t, seq);
    }
}

// methodIter is a type from which we can derive a method
// value that is an iter.Seq.
partial struct methodIter {
}

internal static void Seq⁔(/*this*/ methodIter _, Func<nint, bool> yield) {
    foreach (var i in range(4)) {
        if (!yield(i)) {
            return;
        }
    }
}

// For Type.CanSeq test.
internal static void NonSeq⁔(/*this*/ methodIter _, Action<nint> yield) { }

// methodIter2 is a type from which we can derive a method
// value that is an iter.Seq2.
partial struct methodIter2 {
}

internal static void Seq2⁔(/*this*/ methodIter2 _, Func<nint, nint, bool> yield) {
    foreach (var i in range(4)) {
        if (!yield(i, i + 1)) {
            return;
        }
    }
}

// For Type.CanSeq2 test.
internal static void NonSeq2⁔(/*this*/ methodIter2 _, Action<nint, nint> yield) { }

} // end reflect_test_package
